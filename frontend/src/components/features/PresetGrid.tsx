import {useMemo} from 'react';
import {RefreshCw} from 'lucide-react';
import {Card} from '../primitives/Card';
import {IconButton} from '../primitives/IconButton';
import {PresetTile} from './PresetTile';
import {domain} from '../../../wailsjs/go/models';

interface PresetTileData {
    id: string;
    title: string;
    cost?: number;
    imageUrl?: string;
    style: domain.AlertStyle;
    customized: boolean;
}

export function PresetGrid({rewards, defaultStyle, rewardOverrides, onTest, onEdit, onRefresh, busy}: {
    rewards: domain.TwitchReward[];
    defaultStyle: domain.AlertStyle;
    rewardOverrides: Record<string, domain.AlertStyle>;
    onTest: (id: string) => void;
    onEdit: (id: string) => void;
    onRefresh: () => void;
    busy: boolean;
}) {
    const tiles = useMemo<PresetTileData[]>(() => {
        const rewardTiles = rewards.map((reward) => ({
            id: reward.id,
            title: reward.title,
            cost: reward.cost,
            imageUrl: reward.imageUrl,
            style: rewardOverrides?.[reward.id] ?? defaultStyle,
            customized: Boolean(rewardOverrides?.[reward.id])
        }));
        return [
            {id: 'default', title: 'Default alert', style: defaultStyle, customized: false},
            ...rewardTiles
        ];
    }, [rewards, defaultStyle, rewardOverrides]);

    return (
        <Card
            className="card--presets"
            kicker="Presets"
            action={<IconButton icon={<RefreshCw size={16}/>} aria-label="Refresh rewards" title="Refresh rewards" onClick={onRefresh} disabled={busy}/>}
        >
            <div className="preset-grid">
                {tiles.map((tile) => (
                    <PresetTile
                        key={tile.id}
                        id={tile.id}
                        title={tile.title}
                        cost={tile.cost}
                        imageUrl={tile.imageUrl}
                        style={tile.style}
                        customized={tile.customized}
                        onTest={onTest}
                        onEdit={onEdit}
                        busy={busy}
                    />
                ))}
            </div>
            {rewards.length === 0 && <div className="empty-state">Refresh rewards after Twitch is connected.</div>}
        </Card>
    );
}
