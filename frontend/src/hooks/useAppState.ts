import {useEffect, useMemo, useRef, useState} from 'react';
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
} from '../../wailsjs/go/main/App';
import {domain} from '../../wailsjs/go/models';
import {EventsOn} from '../../wailsjs/runtime/runtime';

export type Field = keyof domain.AlertStyle;

export function useAppState() {
    const [state, setState] = useState<domain.AppState | null>(null);
    const [editingPreset, setEditingPreset] = useState<string | null>(null);
    const [device, setDevice] = useState<domain.DeviceAuthSession | null>(null);
    const [update, setUpdate] = useState<domain.UpdateResult | null>(null);
    const [message, setMessage] = useState('');
    const [busy, setBusy] = useState(false);
    const [lastAlert, setLastAlert] = useState<domain.AlertEvent | null>(null);

    const savedConfigJSON = useRef<string | null>(null);

    useEffect(() => {
        load();
        const offAlert = EventsOn('alert:received', (event: domain.AlertEvent) => setLastAlert(event));
        const offUpdate = EventsOn('update:available', (result: domain.UpdateResult) => setUpdate(result));
        return () => {
            offAlert();
            offUpdate();
        };
    }, []);

    const config = state?.config;
    const rewards = state?.twitch.rewards ?? [];
    const editingStyle = useMemo(() => {
        if (!config || editingPreset === null) return null;
        if (editingPreset === 'default') return config.defaultStyle;
        return config.rewardOverrides?.[editingPreset] ?? config.defaultStyle;
    }, [config, editingPreset]);

    const isDirty = useMemo(() => {
        if (!config || savedConfigJSON.current === null) return false;
        return JSON.stringify(config) !== savedConfigJSON.current;
    }, [config]);

    async function load() {
        const next = await GetAppState();
        savedConfigJSON.current = JSON.stringify(next.config);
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

    async function persist(next: domain.AppConfig, ok = 'Saved') {
        const saved = await SaveConfig(next);
        savedConfigJSON.current = JSON.stringify(saved.config);
        setState(saved);
        setMessage(ok);
    }

    function patchConfig(patch: Partial<domain.AppConfig>) {
        if (!config) return;
        setState({...state!, config: {...config, ...patch} as domain.AppConfig} as domain.AppState);
    }

    function updateStyle(field: Field, value: string | number | boolean) {
        if (!config || editingPreset === null || !editingStyle) return;
        if (editingPreset === 'default') {
            patchConfig({defaultStyle: {...editingStyle, [field]: value} as domain.AlertStyle});
            return;
        }
        const rewardOverrides = {...config.rewardOverrides};
        rewardOverrides[editingPreset] = {...editingStyle, [field]: value} as domain.AlertStyle;
        patchConfig({rewardOverrides});
    }

    async function saveCurrent() {
        if (!config) return;
        await withBusy(() => persist(config), 'Saved');
    }

    async function importAsset(kind: 'image' | 'sound') {
        if (!config || editingPreset === null || !editingStyle) return;
        const asset = await withBusy(() => ImportAsset(kind), kind === 'image' ? 'Image imported' : 'Sound imported');
        const assets = [...config.assets.filter((item) => item.id !== asset.id), asset];
        const field = kind === 'image' ? 'imageAssetId' : 'soundAssetId';
        const nextConfig = {...config, assets} as domain.AppConfig;
        if (editingPreset === 'default') {
            nextConfig.defaultStyle = {...editingStyle, [field]: asset.id} as domain.AlertStyle;
        } else {
            nextConfig.rewardOverrides = {...config.rewardOverrides};
            nextConfig.rewardOverrides[editingPreset] = {...editingStyle, [field]: asset.id} as domain.AlertStyle;
        }
        await persist(nextConfig, kind === 'image' ? 'Image assigned' : 'Sound assigned');
    }

    function clearAsset(field: 'imageAssetId' | 'soundAssetId') {
        updateStyle(field, '');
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
        savedConfigJSON.current = JSON.stringify(next.config);
        setState(next);
        setDevice(null);
    }

    async function disconnectTwitch() {
        const next = await withBusy(() => DisconnectTwitch());
        savedConfigJSON.current = JSON.stringify(next.config);
        setState(next);
    }

    function cancelAuth() {
        setDevice(null);
    }

    async function refreshRewards() {
        const next = await withBusy(() => RefreshRewards(), 'Rewards refreshed');
        savedConfigJSON.current = JSON.stringify(next.config);
        setState(next);
    }

    async function testAlert(presetId: string) {
        const rewardID = presetId === 'default' ? '' : presetId;
        const event = await withBusy(() => SendTestAlert(rewardID), 'Test alert sent');
        setLastAlert(event);
    }

    function openEditor(presetId: string) {
        setEditingPreset(presetId);
    }

    function closeEditor() {
        setEditingPreset(null);
    }

    async function checkUpdates() {
        const result = await withBusy(() => CheckForUpdates(), 'Update check complete');
        setUpdate(result);
    }

    async function setPrereleaseUpdates(enabled: boolean) {
        if (!config) return;
        const next = {...config, includePrereleaseUpdates: enabled} as domain.AppConfig;
        patchConfig({includePrereleaseUpdates: enabled});
        await withBusy(() => persist(next, 'Update channel saved'));
    }

    async function installUpdate() {
        if (!update) return;
        const result = await withBusy(() => DownloadAndInstallUpdate(update), 'Installer launched');
        setUpdate(result);
    }

    async function copyOverlayURL() {
        if (!state) return;
        try {
            await navigator.clipboard.writeText(state.overlayUrl);
            setMessage('OBS URL copied');
        } catch {
            setMessage(state.overlayUrl);
        }
    }

    async function copyDeviceCode() {
        if (!device) return;
        try {
            await navigator.clipboard.writeText(device.userCode);
            setMessage('Device code copied');
        } catch {
            setMessage(device.userCode);
        }
    }

    return {
        state,
        config,
        rewards,
        editingPreset,
        editingStyle,
        device,
        update,
        message,
        busy,
        lastAlert,
        isDirty,
        actions: {
            patchConfig,
            updateStyle,
            saveCurrent,
            importAsset,
            clearAsset,
            openEditor,
            closeEditor,
            beginAuth,
            pollAuth,
            cancelAuth,
            disconnectTwitch,
            refreshRewards,
            testAlert,
            checkUpdates,
            setPrereleaseUpdates,
            installUpdate,
            copyOverlayURL,
            copyDeviceCode,
            openOverlay: () => OpenOverlay(),
            revealDataDir: () => RevealDataDir(),
            quitApp: () => QuitApp()
        }
    };
}

export type AppStateHook = ReturnType<typeof useAppState>;
