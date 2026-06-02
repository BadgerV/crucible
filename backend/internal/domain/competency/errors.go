package competency

import "errors"

var (
	ErrMapNotFound      = errors.New("competency map not found")
	ErrSkillNotFound    = errors.New("skill not found")
	ErrCyclicPrereq     = errors.New("cyclic prerequisite relationship detected")
	ErrInvalidSkillType = errors.New("invalid skill type")
)
