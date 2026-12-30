package calculus

// Surface integrals, Stokes' theorem, and the two applications that make them concrete.
//
// These are the pieces the vector-calculus block was missing: the surface integral of a scalar over
// a graph (where the area element carries the factor sqrt(1 + f_x^2 + f_y^2)), Stokes' theorem (the
// circulation around a boundary as the flux of the curl through any surface spanning it), the curl
// of a field in three dimensions, and the work done by a field along a path.
//
// Every answer is an integer by construction. The surface area uses directions whose normal is a
// Pythagorean triple, so the square root in the area element comes out whole, and the work and the
// curl components are linear forms in the parameters.
import (
	"fmt"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func registerSurface(reg *generator.Registry) {
	reg.Register("calc.vec.surface_area", &surfaceAreaGen{})
	reg.Register("calc.vec.stokes", &stokesGen{})
	reg.Register("calc.vec.curl_3d", &curl3DGen{})
	reg.Register("calc.vec.work", &workGen{})
}

// surfaceAreaGen integrates the area element of a graph over a rectangle. The direction is one whose
// normal has a whole length, so the answer stays an integer.
type surfaceAreaGen struct{}

func (g *surfaceAreaGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	// (a, b, c) with 1 + a^2 + b^2 = c^2.
	type dir struct{ a, b, c int }
	easy := []dir{{0, 0, 1}, {2, 2, 3}}
	hard := []dir{{4, 8, 9}, {12, 12, 17}, {6, 18, 19}}
	dirs := hard
	if ctx.Difficulty < 0.45 {
		dirs = easy
	}
	d := dirs[pickMV(len(dirs))]
	p := small(1, 2+int(ctx.Difficulty*3))
	q := small(1, 2+int(ctx.Difficulty*3))
	return generator.Problem{
		Question: fmt.Sprintf("Encontre a área da superfície da parte do plano \\(z = %dx + %dy\\) que está acima do retângulo \\(0 \\le x \\le %d\\), \\(0 \\le y \\le %d\\).", d.a, d.b, p, q),
		Answer:   fmt.Sprintf("%d", p*q*d.c),
		Explanation: fmt.Sprintf("O elemento de área para um gráfico é sqrt(1 + f_x^2 + f_y^2) dx dy, e aqui esse fator é sqrt(1 + %d + %d) = %d, uma constante, então a área é %d vezes a área do retângulo %d * %d = %d.",
			d.a*d.a, d.b*d.b, d.c, d.c, p, q, p*q*d.c),
		Facts: map[string]string{"area": fmt.Sprintf("%d", p*q*d.c)},
	}
}

// stokesGen uses Stokes' theorem on a flat surface, where the flux of the curl is a constant times
// the area.
type stokesGen struct{}

func (g *stokesGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := small(1, 2+int(ctx.Difficulty*3))
	b := small(1, 2+int(ctx.Difficulty*3))
	p := small(1, 3+int(ctx.Difficulty*3))
	q := small(1, 3+int(ctx.Difficulty*3))
	return generator.Problem{
		Question: fmt.Sprintf("Use o teorema de Stokes para calcular a circulação de \\(\\mathbf{F} = (%dy,\\ %dx,\\ 0)\\) ao longo da fronteira do retângulo \\(0 \\le x \\le %d\\), \\(0 \\le y \\le %d\\) no plano \\(z = 2\\), orientada no sentido anti-horário visto de cima.", a, b, p, q),
		Answer:   fmt.Sprintf("%d", (b-a)*p*q),
		Explanation: fmt.Sprintf("A superfície é plana com vetor normal unitário na direção z, e a componente z do rotacional é dQ/dx - dP/dy = %d - %d = %d. O teorema de Stokes transforma a circulação nessa constante vezes a área: %d * %d * %d = %d.",
			b, a, b-a, b-a, p, q, (b-a)*p*q),
		Facts: map[string]string{"circulation": fmt.Sprintf("%d", (b-a)*p*q)},
	}
}

// curl3DGen asks for one component of the curl of a field in three dimensions, chosen at random so
// the three formulas each appear.
type curl3DGen struct{}

func (g *curl3DGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := small(1, 4+int(ctx.Difficulty*4))
	b := small(1, 4+int(ctx.Difficulty*4))
	c := small(1, 4+int(ctx.Difficulty*4))
	// F = (a y, b z, c x) has curl (-b, -c, -a).
	components := []struct {
		name, answer, why string
	}{
		{"x", fmt.Sprintf("%d", -b), fmt.Sprintf("dR/dy - dQ/dz = 0 - %d", b)},
		{"y", fmt.Sprintf("%d", -c), fmt.Sprintf("dP/dz - dR/dx = 0 - %d", c)},
		{"z", fmt.Sprintf("%d", -a), fmt.Sprintf("dQ/dx - dP/dy = 0 - %d", a)},
	}
	chosen := components[rand.Intn(3)]
	return generator.Problem{
		Question: fmt.Sprintf("Para \\(\\mathbf{F} = (%dy,\\ %dz,\\ %dx)\\), encontre a componente %s de \\(\\nabla \\times \\mathbf{F}\\).", a, b, c, chosen.name),
		Answer:   chosen.answer,
		Explanation: fmt.Sprintf("As componentes do rotacional são as três diferenças de derivadas cruzadas, e a componente %s é %s = %s.",
			chosen.name, chosen.why, chosen.answer),
		Facts: map[string]string{"component": chosen.answer},
	}
}

// workGen is the physical reading of a line integral: the work a constant field does along a
// straight path.
type workGen struct{}

func (g *workGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	a := small(1, 4+int(ctx.Difficulty*4))
	b := small(1, 4+int(ctx.Difficulty*4))
	p := small(1, 4+int(ctx.Difficulty*4))
	q := small(1, 4+int(ctx.Difficulty*4))
	return generator.Problem{
		Question: fmt.Sprintf("Uma força constante \\\\(\\mathbf{F} = (%d, %d)\\\\) atua sobre um objeto que se move em linha reta de \\\\((0,0)\\\\) até \\\\((%d,%d)\\\\). Encontre o trabalho realizado.", a, b, p, q),
		Answer:   fmt.Sprintf("%d", a*p+b*q),
		Explanation: fmt.Sprintf("O trabalho é a integral de F ao longo do caminho e, ao longo de um deslocamento retilíneo, é o produto escalar da força por ele: %d*%d + %d*%d = %d.",
			a, p, b, q, a*p+b*q),
		Facts: map[string]string{"work": fmt.Sprintf("%d", a*p+b*q)},
	}
}
