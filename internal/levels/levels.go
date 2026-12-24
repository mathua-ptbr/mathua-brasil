package levels

type Level struct {
	Min   int
	Title string
}

var All = []Level{
	{0, "Iniciante"},
	{32, "Aprendiz"},
	{64, "Estudante"},
	{96, "Estudioso"},
	{128, "Adepto"},
	{160, "Especialista"},
	{192, "Mestre"},
	{224, "Grão-Mestre"},
	{256, "Arquiteto da Matemática"},
}

func Compute(mastered int) string {
	title := All[0].Title
	for _, l := range All {
		if mastered >= l.Min {
			title = l.Title
		}
	}
	return title
}
