package usecase

func (c *Closet) SavePhoto(id string, raw []byte) error { return c.photos.Save(id, raw) }

func (c *Closet) Photo(id string) ([]byte, error) { return c.photos.Load(id) }

func (c *Closet) photosExist(ids []string) error {
	for _, id := range ids {
		if err := c.photos.Check(id); err != nil {
			return err
		}
	}
	return nil
}
