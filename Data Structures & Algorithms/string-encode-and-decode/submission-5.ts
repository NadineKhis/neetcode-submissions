class Solution {
    delim = '#'
    empty = 'empty'
    /**
     * @param {string[]} strs
     * @return {string}
     */
    encode(strs: string[]): string {
        let encoded = ''
        for (let i = 0; i < strs.length; i++) {
            encoded += strs[i].length + this.delim + strs[i]
        }
        return encoded
    }

    /**
     * @param {string} str
     * @returns {string[]}
     */
    decode(str: string): string[] {
        console.log(str)
        let n = str[0]
        const res = []
        for (let i = 1; i < str.length; i++) {
            console.log(i, str[i])
            if (str[i] == this.delim) {
                if (+n > 0) {
                    res.push(str.slice(i + 1, i + +n + 1))
                    i += +n 
                    n = ''
                } else if (+n == 0) {
                    res.push('')
                }
                continue
            } 
            n += str[i]
        } 
        return res
    }
}
