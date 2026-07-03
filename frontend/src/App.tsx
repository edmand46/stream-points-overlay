import {useEffect, useMemo, useState} from 'react';
import {
    Bell,
    Check,
    Download,
    ExternalLink,
    FolderOpen,
    Image,
    LogOut,
    Music,
    Play,
    Power,
    RefreshCw,
    Save,
    Settings,
    Sparkles,
    RadioTower,
    Volume2
} from 'lucide-react';
import './App.css';
import {
    CheckForUpdates,
    DisconnectTwitch,
    DownloadAndInstallUpdate,
    GetAppState,
    ImportAsset,
    OpenOverlay,
    PollDeviceAuth,
    QuitApp,
    RefreshRewards,
    RevealDataDir,
    SaveConfig,
    SendTestAlert,
    StartDeviceAuth
} from '../wailsjs/go/main/App';
import {main} from '../wailsjs/go/models';
import {EventsOn} from '../wailsjs/runtime/runtime';

type Field = keyof main.AlertStyle;

function App() {
    const [state, setState] = useState<main.AppState | null>(null);
    const [selectedReward, setSelectedReward] = useState('default');
    const [device, setDevice] = useState<main.DeviceAuthSession | null>(null);
    const [update, setUpdate] = useState<main.UpdateResult | null>(null);
    const [message, setMessage] = useState('');
    const [busy, setBusy] = useState(false);
    const [lastAlert, setLastAlert] = useState<main.AlertEvent | null>(null);

    useEffect(() => {
        load();
        const offAlert = EventsOn('alert:received', (event: main.AlertEvent) => setLastAlert(event));
        const offUpdate = EventsOn('update:available', (result: main.UpdateResult) => setUpdate(result));
        return () => {
            offAlert();
            offUpdate();
        };
    }, []);

    const config = state?.config;
    const rewards = state?.twitch.rewards ?? [];
    const selectedStyle = useMemo(() => {
        if (!config) return null;
        if (selectedReward === 'default') return config.defaultStyle;
        return config.rewardOverrides?.[selectedReward] ?? config.defaultStyle;
    }, [config, selectedReward]);

    async function load() {
        const next = await GetAppState();
        setState(next);
    }

    async function withBusy<T>(task: () => Promise<T>, ok?: string) {
        setBusy(true);
        setMessage('');
        try {
            const result = await task();
            if (ok) setMessage(ok);
            return result;
        } catch (error) {
            setMessage(error instanceof Error ? error.message : String(error));
            throw error;
        } finally {
            setBusy(false);
        }
    }

    async function persist(next: main.AppConfig, ok = 'Saved') {
        const saved = await SaveConfig(next);
        setState(saved);
        setMessage(ok);
    }

    function patchConfig(patch: Partial<main.AppConfig>) {
        if (!config) return;
        setState({...state!, config: {...config, ...patch} as main.AppConfig} as main.AppState);
    }

    function updateStyle(field: Field, value: string | number | boolean) {
        if (!config || !selectedStyle) return;
        if (selectedReward === 'default') {
            patchConfig({defaultStyle: {...selectedStyle, [field]: value} as main.AlertStyle});
            return;
        }
        const rewardOverrides = {...config.rewardOverrides};
        rewardOverrides[selectedReward] = {...selectedStyle, [field]: value} as main.AlertStyle;
        patchConfig({rewardOverrides});
    }

    async function saveCurrent() {
        if (!config) return;
        await withBusy(() => persist(config), 'Saved');
    }

    async function importAsset(kind: 'image' | 'sound') {
        if (!config) return;
        const asset = await withBusy(() => ImportAsset(kind), kind === 'image' ? 'Image imported' : 'Sound imported');
        const assets = [...config.assets.filter((item) => item.id !== asset.id), asset];
        const field = kind === 'image' ? 'imageAssetId' : 'soundAssetId';
        const nextConfig = {...config, assets} as main.AppConfig;
        if (selectedReward === 'default') {
            nextConfig.defaultStyle = {...selectedStyle!, [field]: asset.id} as main.AlertStyle;
        } else {
            nextConfig.rewardOverrides = {...config.rewardOverrides};
            nextConfig.rewardOverrides[selectedReward] = {...selectedStyle!, [field]: asset.id} as main.AlertStyle;
        }
        await persist(nextConfig, kind === 'image' ? 'Image assigned' : 'Sound assigned');
    }

    async function beginAuth() {
        if (!config?.twitchClientId?.trim()) {
            setMessage('Client ID is required');
            return;
        }
        const session = await withBusy(() => StartDeviceAuth(config.twitchClientId), 'Device code created');
        setDevice(session);
    }

    async function pollAuth() {
        if (!device) return;
        const next = await withBusy(() => PollDeviceAuth(device.deviceCode), 'Twitch connected');
        setState(next);
        setDevice(null);
    }

    async function refreshRewards() {
        const next = await withBusy(() => RefreshRewards(), 'Rewards refreshed');
        setState(next);
    }

    async function testAlert() {
        const event = await withBusy(() => SendTestAlert(), 'Test alert sent');
        setLastAlert(event);
    }

    async function checkUpdates() {
        const result = await withBusy(() => CheckForUpdates(), 'Update check complete');
        setUpdate(result);
    }

    async function setPrereleaseUpdates(enabled: boolean) {
        if (!config) return;
        const next = {...config, includePrereleaseUpdates: enabled} as main.AppConfig;
        patchConfig({includePrereleaseUpdates: enabled});
        await withBusy(() => persist(next, 'Update channel saved'));
    }

    async function installUpdate() {
        if (!update) return;
        const result = await withBusy(() => DownloadAndInstallUpdate(update), 'Installer launched');
        setUpdate(result);
    }

    function assetUrl(assetId?: string) {
        if (!assetId || !state) return '';
        return state.overlayUrl.replace('/overlay', '/assets/' + encodeURIComponent(assetId));
    }

    const currentReward = rewards.find((reward) => reward.id === selectedReward);
    const previewTitle = currentReward?.title ?? lastAlert?.rewardTitle ?? 'Hydrate';
    const previewUser = lastAlert?.userLogin ?? 'demo_viewer';
    const previewImage = assetUrl(selectedStyle?.imageAssetId) || currentReward?.imageUrl || 'https://static-cdn.jtvnw.net/community-goal-images/default-2.png';
    const audioAsset = config?.assets.find((asset) => asset.id === selectedStyle?.soundAssetId);
    const imageAsset = config?.assets.find((asset) => asset.id === selectedStyle?.imageAssetId);

    if (!state || !config || !selectedStyle) {
        return <div className="boot">Loading StreamPoints Overlay</div>;
    }

    return (
        <main className="shell">
            <header className="topbar">
                <div>
                    <h1>StreamPoints Overlay</h1>
                    <p>{state.overlayUrl}</p>
                </div>
                <div className="status-row">
                    <Status label="Twitch" ok={state.auth.connected}/>
                    <Status label="EventSub" ok={state.twitch.connected}/>
                    <Status label="Overlay" ok={true}/>
                    <button title="Open overlay" onClick={() => OpenOverlay()}><ExternalLink size={17}/></button>
                    <button title="Quit" onClick={() => QuitApp()}><Power size={17}/></button>
                </div>
            </header>

            <section className="quick-grid">
                <Panel title="Twitch" icon={<RadioTower size={18}/>}>
                    <div className="inline">
                        <input value={config.twitchClientId || ''} placeholder="Twitch Client ID" onChange={(e) => patchConfig({twitchClientId: e.target.value})}/>
                        <button onClick={saveCurrent} disabled={busy}><Save size={16}/>Save</button>
                    </div>
                    <div className="actions">
                        <button onClick={beginAuth} disabled={busy}><RadioTower size={16}/>Connect</button>
                        <button onClick={pollAuth} disabled={!device || busy}><Check size={16}/>Poll</button>
                        <button onClick={refreshRewards} disabled={busy}><RefreshCw size={16}/>Rewards</button>
                        <button onClick={async () => setState(await DisconnectTwitch())} disabled={busy}><LogOut size={16}/>Disconnect</button>
                    </div>
                    {device && <div className="code">{device.userCode}</div>}
                    <small>{state.auth.message || state.twitch.lastMessage}</small>
                </Panel>

                <Panel title="OBS" icon={<Bell size={18}/>}>
                    <div className="inline">
                        <input type="number" min={1024} max={65535} value={config.overlayPort} onChange={(e) => patchConfig({overlayPort: Number(e.target.value)})}/>
                        <button onClick={saveCurrent} disabled={busy}><Save size={16}/>Apply</button>
                    </div>
                    <div className="actions">
                        <button onClick={testAlert} disabled={busy}><Play size={16}/>Test</button>
                        <button onClick={() => RevealDataDir()}><FolderOpen size={16}/>Data</button>
                    </div>
                    <small>{state.twitch.lastMessage}</small>
                </Panel>

                <Panel title="Updates" icon={<Download size={18}/>}>
                    <label className="toggle">
                        <input type="checkbox" checked={config.includePrereleaseUpdates} onChange={(e) => void setPrereleaseUpdates(e.target.checked)}/>
                        Prereleases
                    </label>
                    <div className="actions">
                        <button onClick={checkUpdates} disabled={busy}><RefreshCw size={16}/>Check</button>
                        <button onClick={installUpdate} disabled={!update?.available || !update.installerUrl || busy}><Download size={16}/>Install</button>
                    </div>
                    <small>{update?.message || `Version ${state.version}`}</small>
                </Panel>
            </section>

            <section className="workspace">
                <aside className="reward-list">
                    <button className={selectedReward === 'default' ? 'selected' : ''} onClick={() => setSelectedReward('default')}>
                        <Settings size={16}/>Default style
                    </button>
                    {rewards.map((reward) => (
                        <button key={reward.id} className={selectedReward === reward.id ? 'selected' : ''} onClick={() => setSelectedReward(reward.id)}>
                            <span>{reward.title}</span>
                            <small>{reward.cost}</small>
                        </button>
                    ))}
                </aside>

                <section className="editor">
                    <div className="editor-head">
                        <div>
                            <h2>{selectedReward === 'default' ? 'Default style' : currentReward?.title}</h2>
                            <p>{imageAsset?.name || 'Twitch reward image'} · {audioAsset?.name || 'No custom sound'}</p>
                        </div>
                        <button onClick={saveCurrent} disabled={busy}><Save size={16}/>Save style</button>
                    </div>

                    <div className="form-grid">
                        <label>Template<input value={selectedStyle.titleTemplate || ''} onChange={(e) => updateStyle('titleTemplate', e.target.value)}/></label>
                        <label>Duration<input type="number" min={1500} step={250} value={selectedStyle.durationMs} onChange={(e) => updateStyle('durationMs', Number(e.target.value))}/></label>
                        <label>Background<input type="color" value={selectedStyle.backgroundColor || '#2e1263'} onChange={(e) => updateStyle('backgroundColor', e.target.value)}/></label>
                        <label>Text<input type="color" value={selectedStyle.textColor || '#ffffff'} onChange={(e) => updateStyle('textColor', e.target.value)}/></label>
                        <label>Accent<input type="color" value={selectedStyle.accentColor || '#7c3aed'} onChange={(e) => updateStyle('accentColor', e.target.value)}/></label>
                        <label>Volume<input type="range" min={0} max={1} step={0.05} value={selectedStyle.volume} onChange={(e) => updateStyle('volume', Number(e.target.value))}/></label>
                        <label>Animation<select value={selectedStyle.animation || 'pop'} onChange={(e) => updateStyle('animation', e.target.value)}>
                            <option value="pop">Pop</option>
                            <option value="slide">Slide</option>
                            <option value="snap">Snap</option>
                        </select></label>
                        <label>Confetti<select value={selectedStyle.confettiMode || 'user'} onChange={(e) => updateStyle('confettiMode', e.target.value)}>
                            <option value="user">User color</option>
                            <option value="accent">Accent</option>
                        </select></label>
                    </div>

                    <div className="actions">
                        <button onClick={() => importAsset('image')} disabled={busy}><Image size={16}/>Image</button>
                        <button onClick={() => importAsset('sound')} disabled={busy}><Music size={16}/>Sound</button>
                        <label className="toggle"><input type="checkbox" checked={selectedStyle.confettiEnabled} onChange={(e) => updateStyle('confettiEnabled', e.target.checked)}/>Confetti</label>
                    </div>
                </section>

                <section className="preview">
                    <div className="preview-stage">
                        <div className="alert-preview" style={{background: selectedStyle.backgroundColor, color: selectedStyle.textColor, boxShadow: `0 0 42px ${selectedStyle.accentColor}`}}>
                            <img src={previewImage} alt="Reward"/>
                            <div>
                                <strong>{previewUser}</strong>
                                <span>{previewTitle}</span>
                            </div>
                        </div>
                    </div>
                    <div className="meter">
                        <Sparkles size={16}/>
                        <span>{selectedStyle.confettiEnabled ? selectedStyle.confettiMode : 'off'}</span>
                        <Volume2 size={16}/>
                        <span>{Math.round((selectedStyle.volume || 0) * 100)}%</span>
                    </div>
                </section>
            </section>

            <footer>
                <span>{message || state.lastError || 'Ready'}</span>
                <span>{state.dataDir}</span>
            </footer>
        </main>
    );
}

function Panel({title, icon, children}: { title: string; icon: React.ReactNode; children: React.ReactNode }) {
    return <section className="panel"><h2>{icon}{title}</h2>{children}</section>;
}

function Status({label, ok}: { label: string; ok: boolean }) {
    return <span className={ok ? 'status ok' : 'status'}>{label}</span>;
}

export default App;
