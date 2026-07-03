export namespace main {
	
	export class AlertStyle {
	    titleTemplate: string;
	    imageAssetId: string;
	    soundAssetId: string;
	    volume: number;
	    durationMs: number;
	    backgroundColor: string;
	    textColor: string;
	    accentColor: string;
	    animation: string;
	    confettiEnabled: boolean;
	    confettiMode: string;
	
	    static createFrom(source: any = {}) {
	        return new AlertStyle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.titleTemplate = source["titleTemplate"];
	        this.imageAssetId = source["imageAssetId"];
	        this.soundAssetId = source["soundAssetId"];
	        this.volume = source["volume"];
	        this.durationMs = source["durationMs"];
	        this.backgroundColor = source["backgroundColor"];
	        this.textColor = source["textColor"];
	        this.accentColor = source["accentColor"];
	        this.animation = source["animation"];
	        this.confettiEnabled = source["confettiEnabled"];
	        this.confettiMode = source["confettiMode"];
	    }
	}
	export class AlertEvent {
	    id: string;
	    userLogin: string;
	    userId: string;
	    userColor: string;
	    rewardId: string;
	    rewardTitle: string;
	    rewardCost: number;
	    rewardImage: string;
	    style: AlertStyle;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new AlertEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.userLogin = source["userLogin"];
	        this.userId = source["userId"];
	        this.userColor = source["userColor"];
	        this.rewardId = source["rewardId"];
	        this.rewardTitle = source["rewardTitle"];
	        this.rewardCost = source["rewardCost"];
	        this.rewardImage = source["rewardImage"];
	        this.style = this.convertValues(source["style"], AlertStyle);
	        this.createdAt = this.convertValues(source["createdAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Asset {
	    id: string;
	    kind: string;
	    name: string;
	    path: string;
	    mime: string;
	    size: number;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Asset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.mime = source["mime"];
	        this.size = source["size"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AppConfig {
	    version: number;
	    overlayPort: number;
	    twitchClientId: string;
	    includePrereleaseUpdates: boolean;
	    defaultStyle: AlertStyle;
	    rewardOverrides: Record<string, AlertStyle>;
	    assets: Asset[];
	
	    static createFrom(source: any = {}) {
	        return new AppConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.overlayPort = source["overlayPort"];
	        this.twitchClientId = source["twitchClientId"];
	        this.includePrereleaseUpdates = source["includePrereleaseUpdates"];
	        this.defaultStyle = this.convertValues(source["defaultStyle"], AlertStyle);
	        this.rewardOverrides = this.convertValues(source["rewardOverrides"], AlertStyle, true);
	        this.assets = this.convertValues(source["assets"], Asset);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Capabilities {
	    twitchDeviceCode: boolean;
	    keyringTokens: boolean;
	    localOverlay: boolean;
	    githubUpdates: boolean;
	    trayBackground: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Capabilities(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.twitchDeviceCode = source["twitchDeviceCode"];
	        this.keyringTokens = source["keyringTokens"];
	        this.localOverlay = source["localOverlay"];
	        this.githubUpdates = source["githubUpdates"];
	        this.trayBackground = source["trayBackground"];
	    }
	}
	export class UpdateResult {
	    available: boolean;
	    current: string;
	    latest: string;
	    name: string;
	    url: string;
	    installerUrl: string;
	    portableUrl: string;
	    checksumUrl: string;
	    prerelease: boolean;
	    publishedAt: string;
	    releaseNotes: string;
	    message: string;
	    downloadedTo?: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.installerUrl = source["installerUrl"];
	        this.portableUrl = source["portableUrl"];
	        this.checksumUrl = source["checksumUrl"];
	        this.prerelease = source["prerelease"];
	        this.publishedAt = source["publishedAt"];
	        this.releaseNotes = source["releaseNotes"];
	        this.message = source["message"];
	        this.downloadedTo = source["downloadedTo"];
	    }
	}
	export class TwitchReward {
	    id: string;
	    title: string;
	    cost: number;
	    prompt: string;
	    backgroundColor: string;
	    imageUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new TwitchReward(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.cost = source["cost"];
	        this.prompt = source["prompt"];
	        this.backgroundColor = source["backgroundColor"];
	        this.imageUrl = source["imageUrl"];
	    }
	}
	export class TwitchStatus {
	    connected: boolean;
	    sessionId: string;
	    lastMessage: string;
	    rewards: TwitchReward[];
	
	    static createFrom(source: any = {}) {
	        return new TwitchStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.sessionId = source["sessionId"];
	        this.lastMessage = source["lastMessage"];
	        this.rewards = this.convertValues(source["rewards"], TwitchReward);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AuthStatus {
	    connected: boolean;
	    userId: string;
	    userLogin: string;
	    displayName: string;
	    // Go type: time
	    expiresAt: any;
	    scopes: string[];
	    message: string;
	    needsClientId: boolean;
	    needsDeviceAuth: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AuthStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.userId = source["userId"];
	        this.userLogin = source["userLogin"];
	        this.displayName = source["displayName"];
	        this.expiresAt = this.convertValues(source["expiresAt"], null);
	        this.scopes = source["scopes"];
	        this.message = source["message"];
	        this.needsClientId = source["needsClientId"];
	        this.needsDeviceAuth = source["needsDeviceAuth"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AppState {
	    config: AppConfig;
	    auth: AuthStatus;
	    twitch: TwitchStatus;
	    overlayUrl: string;
	    dataDir: string;
	    assetsDir: string;
	    version: string;
	    lastUpdate?: UpdateResult;
	    lastError?: string;
	    capabilities: Capabilities;
	
	    static createFrom(source: any = {}) {
	        return new AppState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.config = this.convertValues(source["config"], AppConfig);
	        this.auth = this.convertValues(source["auth"], AuthStatus);
	        this.twitch = this.convertValues(source["twitch"], TwitchStatus);
	        this.overlayUrl = source["overlayUrl"];
	        this.dataDir = source["dataDir"];
	        this.assetsDir = source["assetsDir"];
	        this.version = source["version"];
	        this.lastUpdate = this.convertValues(source["lastUpdate"], UpdateResult);
	        this.lastError = source["lastError"];
	        this.capabilities = this.convertValues(source["capabilities"], Capabilities);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	export class DeviceAuthSession {
	    deviceCode: string;
	    userCode: string;
	    verificationUri: string;
	    expiresIn: number;
	    interval: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new DeviceAuthSession(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.deviceCode = source["deviceCode"];
	        this.userCode = source["userCode"];
	        this.verificationUri = source["verificationUri"];
	        this.expiresIn = source["expiresIn"];
	        this.interval = source["interval"];
	        this.message = source["message"];
	    }
	}
	
	

}

