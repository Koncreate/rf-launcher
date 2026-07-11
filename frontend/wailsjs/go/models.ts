export namespace config {
	
	export class Advanced {
	    log_level: string;
	    crash_upload: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Advanced(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.log_level = source["log_level"];
	        this.crash_upload = source["crash_upload"];
	    }
	}
	export class Game {
	    launch_arguments: string;
	    graphics_preset: string;
	    verify_on_startup: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Game(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.launch_arguments = source["launch_arguments"];
	        this.graphics_preset = source["graphics_preset"];
	        this.verify_on_startup = source["verify_on_startup"];
	    }
	}
	export class Downloads {
	    download_limit: number;
	    parallel_downloads: number;
	    cache_size: number;
	
	    static createFrom(source: any = {}) {
	        return new Downloads(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.download_limit = source["download_limit"];
	        this.parallel_downloads = source["parallel_downloads"];
	        this.cache_size = source["cache_size"];
	    }
	}
	export class General {
	    launch_on_startup: boolean;
	    auto_update: boolean;
	    close_to_tray: boolean;
	    theme: string;
	
	    static createFrom(source: any = {}) {
	        return new General(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.launch_on_startup = source["launch_on_startup"];
	        this.auto_update = source["auto_update"];
	        this.close_to_tray = source["close_to_tray"];
	        this.theme = source["theme"];
	    }
	}
	export class Config {
	    general: General;
	    downloads: Downloads;
	    game: Game;
	    advanced: Advanced;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.general = this.convertValues(source["general"], General);
	        this.downloads = this.convertValues(source["downloads"], Downloads);
	        this.game = this.convertValues(source["game"], Game);
	        this.advanced = this.convertValues(source["advanced"], Advanced);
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
	
	

}

export namespace launcher {
	
	export class PlanFile {
	    path: string;
	    size: number;
	    state: string;
	
	    static createFrom(source: any = {}) {
	        return new PlanFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.size = source["size"];
	        this.state = source["state"];
	    }
	}
	export class Plan {
	    version: string;
	    channel: string;
	    total_bytes: number;
	    files: PlanFile[];
	
	    static createFrom(source: any = {}) {
	        return new Plan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.channel = source["channel"];
	        this.total_bytes = source["total_bytes"];
	        this.files = this.convertValues(source["files"], PlanFile);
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

}

export namespace main {
	
	export class AuthStatus {
	    authenticated: boolean;
	    provider: string;
	    user_id: string;
	
	    static createFrom(source: any = {}) {
	        return new AuthStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.authenticated = source["authenticated"];
	        this.provider = source["provider"];
	        this.user_id = source["user_id"];
	    }
	}
	export class StatusView {
	    authenticated: boolean;
	    owned_products: string[];
	    subscription: string;
	    latest_version: string;
	    release_channel: string;
	    installed_version: string;
	
	    static createFrom(source: any = {}) {
	        return new StatusView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.authenticated = source["authenticated"];
	        this.owned_products = source["owned_products"];
	        this.subscription = source["subscription"];
	        this.latest_version = source["latest_version"];
	        this.release_channel = source["release_channel"];
	        this.installed_version = source["installed_version"];
	    }
	}

}

