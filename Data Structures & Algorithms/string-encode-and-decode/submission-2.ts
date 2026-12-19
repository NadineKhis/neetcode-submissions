class Solution {
    encodeWith = '-;-'
    empty = 'empty'
    /**
     * @param {string[]} strs
     * @return {string}
     */
    encode(strs: string[]): string {
        if (!strs.length) {
            return this.empty
        } 
        let encoded = ''
        for (let i = 0; i < strs.length; i++) {
            if (i < strs.length - 1) {
                encoded += strs[i] + this.encodeWith;
            } else {
                encoded += strs[i]
            }
        }
        return encoded
    }

    /**
     * @param {string} str
     * @returns {string[]}
     */
    decode(str: string): string[] {
        // let decoded = []
        if (str == this.empty) {
            return []
        }
        return str.split(this.encodeWith)
    }
}
