export namespace main {
	
	export class AppInfo {
	    baseDir: string;
	    exePath: string;
	    exeFound: boolean;
	    iniPath: string;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.baseDir = source["baseDir"];
	        this.exePath = source["exePath"];
	        this.exeFound = source["exeFound"];
	        this.iniPath = source["iniPath"];
	    }
	}
	export class InputFile {
	    name: string;
	    path: string;
	    size: number;
	    isRef: boolean;
	
	    static createFrom(source: any = {}) {
	        return new InputFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.size = source["size"];
	        this.isRef = source["isRef"];
	    }
	}
	export class StitchOptions {
	    imgDir: string;
	    outDir: string;
	    finalMegapix: number;
	    confidenceThreshold: number;
	    output: string;
	    fixBorder: boolean;
	    detector: string;
	    correctGradient: boolean;
	    bgWhiteBalance: boolean;
	    defringe: boolean;
	    vignetteCorrection: boolean;
	    localContrast: boolean;
	    denoise: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StitchOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.imgDir = source["imgDir"];
	        this.outDir = source["outDir"];
	        this.finalMegapix = source["finalMegapix"];
	        this.confidenceThreshold = source["confidenceThreshold"];
	        this.output = source["output"];
	        this.fixBorder = source["fixBorder"];
	        this.detector = source["detector"];
	        this.correctGradient = source["correctGradient"];
	        this.bgWhiteBalance = source["bgWhiteBalance"];
	        this.defringe = source["defringe"];
	        this.vignetteCorrection = source["vignetteCorrection"];
	        this.localContrast = source["localContrast"];
	        this.denoise = source["denoise"];
	    }
	}
	export class LoadedINI {
	    options: StitchOptions;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new LoadedINI(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.options = this.convertValues(source["options"], StitchOptions);
	        this.path = source["path"];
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
	export class OutputFile {
	    label: string;
	    name: string;
	    path: string;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new OutputFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.size = source["size"];
	    }
	}
	export class RunResult {
	    success: boolean;
	    cancelled: boolean;
	    exitCode: number;
	    error: string;
	    durationMs: number;
	    command: string;
	    outputs: OutputFile[];
	
	    static createFrom(source: any = {}) {
	        return new RunResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.cancelled = source["cancelled"];
	        this.exitCode = source["exitCode"];
	        this.error = source["error"];
	        this.durationMs = source["durationMs"];
	        this.command = source["command"];
	        this.outputs = this.convertValues(source["outputs"], OutputFile);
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

