func hasDuplicate(nums []int) bool {
    hashmap := make(map[int]int)
    for _,n := range(nums){
        hashmap[n] += 1
        val, _ := hashmap[n]
        if val > 1 {
            return true
        }
    }
    return false
}
