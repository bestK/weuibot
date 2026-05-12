export namespace config {
	
	export class AIConfig {
	    provider: string;
	    api_key: string;
	    model: string;
	    base_url: string;
	    mode: string;
	
	    static createFrom(source: any = {}) {
	        return new AIConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.api_key = source["api_key"];
	        this.model = source["model"];
	        this.base_url = source["base_url"];
	        this.mode = source["mode"];
	    }
	}
	export class AILogConfig {
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AILogConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	    }
	}
	export class AuthConfig {
	    bearer_token: string;
	
	    static createFrom(source: any = {}) {
	        return new AuthConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bearer_token = source["bearer_token"];
	    }
	}
	export class RequestLogConfig {
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RequestLogConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	    }
	}
	export class RotationConfig {
	    max_size: number;
	    max_backups: number;
	    max_age: number;
	    compress: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RotationConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.max_size = source["max_size"];
	        this.max_backups = source["max_backups"];
	        this.max_age = source["max_age"];
	        this.compress = source["compress"];
	    }
	}
	export class LogConfig {
	    level: string;
	    file_path: string;
	    console: boolean;
	    rotation: RotationConfig;
	    ai: AILogConfig;
	    request: RequestLogConfig;
	
	    static createFrom(source: any = {}) {
	        return new LogConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.file_path = source["file_path"];
	        this.console = source["console"];
	        this.rotation = this.convertValues(source["rotation"], RotationConfig);
	        this.ai = this.convertValues(source["ai"], AILogConfig);
	        this.request = this.convertValues(source["request"], RequestLogConfig);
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
	export class HookConfig {
	    enabled: boolean;
	    script_path: string;
	
	    static createFrom(source: any = {}) {
	        return new HookConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.script_path = source["script_path"];
	    }
	}
	export class ServerConfig {
	    port: number;
	
	    static createFrom(source: any = {}) {
	        return new ServerConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.port = source["port"];
	    }
	}
	export class Config {
	    server: ServerConfig;
	    auth: AuthConfig;
	    ai: AIConfig;
	    hook: HookConfig;
	    log: LogConfig;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.server = this.convertValues(source["server"], ServerConfig);
	        this.auth = this.convertValues(source["auth"], AuthConfig);
	        this.ai = this.convertValues(source["ai"], AIConfig);
	        this.hook = this.convertValues(source["hook"], HookConfig);
	        this.log = this.convertValues(source["log"], LogConfig);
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

