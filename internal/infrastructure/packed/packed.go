package packed

import "inkgem/internal/application"

// Sources are all the data built in, which the pages show. A failure is a build defect.
func Sources() (application.Sources, error) {
	structures, err := Structures()
	if err != nil {
		return application.Sources{}, err
	}
	indices, err := Optics()
	if err != nil {
		return application.Sources{}, err
	}
	stones, err := Gems()
	if err != nil {
		return application.Sources{}, err
	}
	spectra, err := Spectra()
	if err != nil {
		return application.Sources{}, err
	}
	found, err := Origins()
	if err != nil {
		return application.Sources{}, err
	}
	treated, err := Treatments()
	if err != nil {
		return application.Sources{}, err
	}
	light, err := Photos()
	if err != nil {
		return application.Sources{}, err
	}
	return application.Sources{
		Structures: structures, Optics: &indices, Stones: stones,
		Spectra: &spectra, Origins: found, Treated: treated, Photos: light,
	}, nil
}
