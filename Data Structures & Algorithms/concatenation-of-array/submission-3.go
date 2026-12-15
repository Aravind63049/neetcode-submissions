func getConcatenation(nums []int) []int {
    arr := make([] int,2*len(nums))
	for i := 0;i<len(nums);i++{
		arr[i] = nums[i]
		arr[i+len(nums)] = nums[i];
	}
	return arr;

}
