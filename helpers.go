package main

func CreateTaskId(Tasks []Task) int {
	if len(Tasks) == 0 {
		return 1
	}
	lastTask := Tasks[len(Tasks)-1:]
	return lastTask[0].ID + 1
}
