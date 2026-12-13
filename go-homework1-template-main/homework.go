package homework01

import (
	"sort"
	"strconv"
)

// 1. 只出现一次的数字
// 给定一个非空整数数组，除了某个元素只出现一次以外，其余每个元素均出现两次。找出那个只出现了一次的元素。
func SingleNumber(nums []int) int {
	var result = 0
	for i := 0; i < len(nums); i++ {
		result ^= nums[i]
	}
	// fmt.Println()
	return result
}

// 2. 回文数
// 判断一个整数是否是回文数
func IsPalindrome(x int) bool {
	numStr := strconv.Itoa(x)
	var leftIndex = 0
	var rightIndex = len(numStr) - 1

	for leftIndex < rightIndex {
		if numStr[leftIndex] != numStr[rightIndex] {
			return false
		}
		leftIndex++
		rightIndex--
	}
	return true
}

// 3. 有效的括号
// 给定一个只包括 '(', ')', '{', '}', '[', ']' 的字符串，判断字符串是否有效
func IsValid(s string) bool {

	ziFuShu := len(s)
	if ziFuShu%2 == 1 {
		return false
	}

	kuoHaoDuiYing := map[byte]byte{
		')': '(',
		']': '[',
		'}': '{',
	}

	stack := []byte{}

	for i := 0; i < ziFuShu; i++ {
		dangQianZiFu := s[i]
		duiYingZuoKuoHao, isYouKuoHao := kuoHaoDuiYing[dangQianZiFu]

		if isYouKuoHao {
			if len(stack) == 0 || stack[len(stack)-1] != duiYingZuoKuoHao {
				return false
			}
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, dangQianZiFu)
		}
	}

	return len(stack) == 0

}

// 4. 最长公共前缀
// 查找字符串数组中的最长公共前缀
func LongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	prefix := strs[0]

	for i := 1; i < len(strs); i++ {
		s := strs[i]
		j := 0
		for j < len(prefix) && j < len(s) && prefix[j] == s[j] {
			j++
		}
		prefix = prefix[:j]
		if prefix == "" {
			break
		}
	}
	return prefix
}

// 5. 加一
// 给定一个由整数组成的非空数组所表示的非负整数，在该数的基础上加一
func PlusOne(digits []int) []int {
	carry := 1
	for i := len(digits) - 1; i >= 0; i-- {
		sum := digits[i] + carry
		if sum == 10 {
			digits[i] = 0
			carry = 1
		} else {
			digits[i] = sum
			carry = 0
		}
	}
	if carry == 1 {
		digits = append([]int{1}, digits...)
	}
	return digits
}

// 6. 删除有序数组中的重复项
// 给你一个有序数组 nums ，请你原地删除重复出现的元素，使每个元素只出现一次，返回删除后数组的新长度。
// 不要使用额外的数组空间，你必须在原地修改输入数组并在使用 O(1) 额外空间的条件下完成。
func RemoveDuplicates(nums []int) int {
	// 边界：数组为空，直接返回0
	if len(nums) == 0 {
		return 0
	}
	slowIndex := 0

	for fastIndex := 1; fastIndex < len(nums); fastIndex++ {
		if nums[slowIndex] != nums[fastIndex] {
			slowIndex++                       // 慢指针后移
			nums[slowIndex] = nums[fastIndex] // 把新值放到慢指针位置
		}
	}
	return slowIndex + 1
}

// 7. 合并区间
// 以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。
// 请你合并所有重叠的区间，并返回一个不重叠的区间数组，该数组需恰好覆盖输入中的所有区间。
func Merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return [][]int{}
	}
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	res := [][]int{intervals[0]}

	for i := 1; i < len(intervals); i++ {
		last := res[len(res)-1]
		cur := intervals[i]

		if cur[0] <= last[1] {
			if cur[1] > last[1] {
				res[len(res)-1][1] = cur[1]
			}
		} else {
			res = append(res, cur)
		}
	}
	return res
}

// 8. 两数之和
// 给定一个整数数组 nums 和一个目标值 target，请你在该数组中找出和为目标值的那两个整数
func TwoSum(nums []int, target int) []int {
	hashMap := make(map[int]int)

	for i, num := range nums {
		another := target - num
		if index, exists := hashMap[another]; exists {
			return []int{index, i}
		}
		hashMap[num] = i
	}

	return []int{}
}
