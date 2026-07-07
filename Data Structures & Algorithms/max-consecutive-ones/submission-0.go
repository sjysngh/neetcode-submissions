func findMaxConsecutiveOnes(nums []int) int {
    max_count := 0
    for i := 0; i < len(nums); i++ {
        count := 0
        if nums[i] == 1 {
            count += 1
            for j := i + 1; j < len(nums); j++ {
                if nums[j] != 1 {
                    break
                } else {
                    count += 1
                }
            }
        }
        if count >= max_count {
            max_count = count
        }
    }
    return max_count
}
