export namespace main {
	
	export class Entry {
	    id: number;
	    kind: string;
	    category: string;
	    subcategory: string;
	    title: string;
	    memo: string;
	    amount: number;
	    account: string;
	    date: string;
	    receipt_path: string;
	    created_at: string;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.category = source["category"];
	        this.subcategory = source["subcategory"];
	        this.title = source["title"];
	        this.memo = source["memo"];
	        this.amount = source["amount"];
	        this.account = source["account"];
	        this.date = source["date"];
	        this.receipt_path = source["receipt_path"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	    }
	}

}

