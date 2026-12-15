package contactService

import "context"

func (s *ContactService) CheckDuplicate(ctx context.Context, phone string) (int64, bool, error) {
	return s.contactStorage.CheckDuplicate(ctx, phone)
}
