package instrument

import "context"

type Service struct{ Repo *Repository }

func (s *Service) Create(_ context.Context, v Instrument) error {
	if v.PriceScale < 0 {
		v.PriceScale = 2
	}
	go s.Repo.Put(v)
	return nil
}
