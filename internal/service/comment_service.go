package service

import (
	"errors"
)

// DeleteComment ensures only the author can trigger the recursive delete
func (s *CommentService) DeleteComment(commentID string, requestingUserID string) error {
	// 1. Fetch the comment to see who owns it
	comment, err := s.repo.GetByID(commentID)
	if err != nil {
		return err 
	}

	// 2. Authorization Check
	if comment.UserID.String() != requestingUserID {
		return errors.New("unauthorized: you do not own this comment")
	}

	// 3. Call the repository method we created in Step 1
	return s.repo.DeleteSubtree(commentID)
}
