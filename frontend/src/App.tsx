import {ReactNode, useState} from 'react';
import './App.css';
import {Field, useAppState} from './hooks/useAppState';
import {SettingsModal} from './components/features/SettingsModal';
import {DeviceAuthModal} from './components/features/DeviceAuthModal';
import {StyleBuilder} from './components/features/StyleBuilder';
import {ChevronDown, Copy, Plus, Play, Save, Signal} from 'lucide-react';
import {cx} from './lib/cx';

function HeaderStatusButton({
    connected,
    eventSubConnected,
    displayName,
    busy,
    onClick
}: {
    connected: boolean;
    eventSubConnected: boolean;
    displayName: string;
    busy: boolean;
    onClick: () => void;
}) {
    const tone = connected && eventSubConnected ? 'ok' : connected ? 'warn' : 'offline';
    const title = connected ? displayName : 'Connect Twitch';
    const detail = connected ? (eventSubConnected ? 'Alerts connected' : 'EventSub offline') : 'Authorize to start';

    return (
        <button className={cx('simple-auth-button', `is-${tone}`)} type="button" onClick={onClick} disabled={busy}>
            <span className="simple-status-dot" aria-hidden="true"/>
            <span>
                <strong>{title}</strong>
                <small>{detail}</small>
            </span>
        </button>
    );
}

function ToolbarButton({children, icon, onClick, disabled, emphasis = false, title}: {
    children?: ReactNode;
    icon: ReactNode;
    onClick: () => void;
    disabled?: boolean;
    emphasis?: boolean;
    title?: string;
}) {
    return (
        <button className={cx('simple-toolbar-button', emphasis && 'is-primary')} type="button" onClick={onClick} disabled={disabled} title={title}>
            {icon}
            {children && <span>{children}</span>}
        </button>
    );
}

function RewardRow({
    title,
    detail,
    accent,
    customized,
    expanded,
    onToggle,
    children
}: {
    title: string;
    detail: string;
    accent?: string;
    customized: boolean;
    expanded: boolean;
    onToggle: () => void;
    children?: ReactNode;
}) {
    return (
        <article className={cx('simple-reward-row', expanded && 'is-expanded')}>
            <button className="simple-reward-summary" type="button" onClick={onToggle} aria-expanded={expanded}>
                <span className="simple-reward-swatch" style={accent ? {backgroundColor: accent} : undefined}/>
                <span className="simple-reward-copy">
                    <strong>{title}</strong>
                    <small>{detail}</small>
                </span>
                <span className={cx('simple-reward-badge', customized && 'is-customized')}>
                    {customized ? 'Custom' : 'Default'}
                </span>
                <ChevronDown size={18} className="simple-row-chevron" aria-hidden="true"/>
            </button>
            {expanded && children}
        </article>
    );
}

function App() {
    const {state, config, rewards, editingPreset, editingStyle, device, update, busy, isDirty, actions} = useAppState();
    const [settingsOpen, setSettingsOpen] = useState(false);

    if (!state || !config) {
        return <div className="boot">Loading StreamPoints Overlay</div>;
    }

    const overlayReady = Boolean(state.overlayUrl);
    const displayName = state.auth.displayName || state.auth.userLogin || 'Twitch connected';
    const imageAsset = editingStyle ? config.assets.find((asset) => asset.id === editingStyle.imageAssetId) : undefined;
    const audioAsset = editingStyle ? config.assets.find((asset) => asset.id === editingStyle.soundAssetId) : undefined;

    async function handleAuthClick() {
        if (!state?.auth.connected && config?.twitchClientId?.trim()) {
            await actions.beginAuth();
            return;
        }
        setSettingsOpen(true);
    }

    function togglePreset(presetId: string) {
        if (editingPreset === presetId) {
            actions.closeEditor();
            return;
        }
        actions.openEditor(presetId);
    }

    function updateExpandedStyle(field: Field, value: string | number | boolean) {
        if (!editingPreset) return;
        actions.updateStyle(field, value);
    }

    async function testExpandedAlert() {
        if (!editingPreset) return;
        await actions.testAlert(editingPreset);
    }

    async function copyOverlayURL() {
        await actions.copyOverlayURL();
    }

    return (
        <main className="shell simple-shell">
            <header className="simple-header">
                <div className="simple-title">
                    <strong>StreamPoints Overlay</strong>
                    <span>v{state.version}</span>
                </div>
                <HeaderStatusButton
                    connected={state.auth.connected}
                    eventSubConnected={state.twitch.connected}
                    displayName={displayName}
                    busy={busy}
                    onClick={handleAuthClick}
                />
            </header>

            <section className="simple-rewards-panel" aria-labelledby="rewards-title">
                <div className="simple-panel-head">
                    <div>
                        <h1 id="rewards-title">Rewards</h1>
                        <p>Default alert first, then every Twitch reward you add or sync.</p>
                    </div>
                    <ToolbarButton
                        icon={<Plus size={18}/>}
                        onClick={actions.refreshRewards}
                        disabled={busy || !state.auth.connected}
                        title="Add rewards from Twitch"
                        emphasis
                    >
                        Add
                    </ToolbarButton>
                </div>

                <div className="simple-reward-list">
                    <RewardRow
                        title="Default alert"
                        detail="Fallback style for rewards without a custom setup."
                        accent={config.defaultStyle.accentColor}
                        customized={false}
                        expanded={editingPreset === 'default'}
                        onToggle={() => togglePreset('default')}
                    >
                        {editingPreset === 'default' && editingStyle && (
                            <div className="simple-inline-editor">
                                <StyleBuilder
                                    style={editingStyle}
                                    imageAsset={imageAsset}
                                    audioAsset={audioAsset}
                                    onUpdateStyle={updateExpandedStyle}
                                    onImportAsset={actions.importAsset}
                                    onClearAsset={actions.clearAsset}
                                    busy={busy}
                                />
                                <div className="simple-editor-actions">
                                    <ToolbarButton icon={<Play size={16}/>} onClick={testExpandedAlert} disabled={busy || !overlayReady}>
                                        Test
                                    </ToolbarButton>
                                    <ToolbarButton icon={<Copy size={16}/>} onClick={copyOverlayURL} disabled={busy || !overlayReady}>
                                        Copy OBS URL
                                    </ToolbarButton>
                                    <ToolbarButton icon={<Save size={16}/>} onClick={actions.saveCurrent} disabled={busy || !isDirty} emphasis={isDirty}>
                                        {isDirty ? 'Save' : 'Saved'}
                                    </ToolbarButton>
                                </div>
                            </div>
                        )}
                    </RewardRow>

                    {rewards.map((reward) => {
                        const customized = Boolean(config.rewardOverrides?.[reward.id]);
                        return (
                            <RewardRow
                                key={reward.id}
                                title={reward.title}
                                detail={`${reward.cost} points${reward.prompt ? ` - ${reward.prompt}` : ''}`}
                                accent={reward.backgroundColor}
                                customized={customized}
                                expanded={editingPreset === reward.id}
                                onToggle={() => togglePreset(reward.id)}
                            >
                                {editingPreset === reward.id && editingStyle && (
                                    <div className="simple-inline-editor">
                                        <StyleBuilder
                                            style={editingStyle}
                                            imageAsset={imageAsset}
                                            audioAsset={audioAsset}
                                            onUpdateStyle={updateExpandedStyle}
                                            onImportAsset={actions.importAsset}
                                            onClearAsset={actions.clearAsset}
                                            busy={busy}
                                        />
                                        <div className="simple-editor-actions">
                                            <ToolbarButton icon={<Play size={16}/>} onClick={testExpandedAlert} disabled={busy || !overlayReady}>
                                                Test
                                            </ToolbarButton>
                                            <ToolbarButton icon={<Copy size={16}/>} onClick={copyOverlayURL} disabled={busy || !overlayReady}>
                                                Copy OBS URL
                                            </ToolbarButton>
                                            <ToolbarButton icon={<Save size={16}/>} onClick={actions.saveCurrent} disabled={busy || !isDirty} emphasis={isDirty}>
                                                {isDirty ? 'Save' : 'Saved'}
                                            </ToolbarButton>
                                        </div>
                                    </div>
                                )}
                            </RewardRow>
                        );
                    })}
                </div>

                {rewards.length === 0 && (
                    <div className="simple-empty-state">
                        <Signal size={18}/>
                        <span>Connect Twitch, then press <strong>Add</strong> to sync rewards.</span>
                    </div>
                )}
            </section>

            <SettingsModal
                open={settingsOpen}
                onClose={() => setSettingsOpen(false)}
                clientId={config.twitchClientId || ''}
                onClientIdChange={(value) => actions.patchConfig({twitchClientId: value})}
                onSaveClientId={actions.saveCurrent}
                onConnect={actions.beginAuth}
                authMessage={state.auth.message}
                twitchConnected={state.auth.connected}
                onDisconnect={actions.disconnectTwitch}
                overlayUrl={state.overlayUrl}
                port={config.overlayPort}
                onPortChange={(value) => actions.patchConfig({overlayPort: value})}
                onApplyPort={actions.saveCurrent}
                onOpenOverlay={() => actions.openOverlay()}
                onRevealDataDir={() => actions.revealDataDir()}
                update={update}
                version={state.version}
                includePrerelease={config.includePrereleaseUpdates}
                onTogglePrerelease={actions.setPrereleaseUpdates}
                onCheckUpdates={actions.checkUpdates}
                onInstallUpdate={actions.installUpdate}
                busy={busy}
            />

            <DeviceAuthModal
                device={device}
                onClose={() => actions.cancelAuth()}
                onOpenVerification={() => device && window.open(device.verificationUri, '_blank')}
                onCopyDeviceCode={actions.copyDeviceCode}
                onPollAuth={actions.pollAuth}
                busy={busy}
            />
        </main>
    );
}

export default App;
