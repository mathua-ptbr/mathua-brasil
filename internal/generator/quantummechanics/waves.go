package quantummechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func wavesConcepts() []qmGen {
	return []qmGen{
		{id: "qm.wave.traveling_waves", label: "Traveling waves and the linear wave equation", gen: genTravelingWaves},
		{id: "qm.wave.standing_waves", label: "Standing waves and boundary harmonics", gen: genStandingWaves},
		{id: "qm.wave.superposition_beats", label: "Wave superposition and beat frequencies", gen: genSuperpositionBeats},
		{id: "qm.wave.doppler_effect", label: "Acoustic and relativistic Doppler shifts", gen: genDopplerEffect},
		{id: "qm.wave.phase_group_velocity", label: "Dispersion relations, phase velocity and group velocity", gen: genPhaseGroupVelocity},
		{id: "qm.wave.geometric_optics", label: "Fermat's principle, mirrors and thin lenses", gen: genGeometricOptics},
		{id: "qm.wave.double_slit", label: "Coherence and Young's double-slit interference", gen: genDoubleSlit},
		{id: "qm.wave.thin_films", label: "Thin-film interference and phase shifts", gen: genThinFilms},
		{id: "qm.wave.fraunhofer_diffraction", label: "Single-slit and grating Fraunhofer diffraction", gen: genFraunhoferDiffraction},
		{id: "qm.wave.rayleigh_resolution", label: "Circular apertures and the Rayleigh resolution criterion", gen: genRayleighResolution},
	}
}

func genTravelingWaves(kp int) generator.Problem {
	switch kp {
	case 1:
		k := randRange(1, 20)
		omega := randRange(100, 5000)
		v := float64(omega) / float64(k)
		ans := fmt2(v)
		return makeProblem("wave_travel_phase", kp,
			fmt.Sprintf(`A sinusoidal traveling wave in a linear medium has the form $y(x,t) = A\cos(kx - \omega t + \phi)$ with wavenumber $k = %d\,\text{rad/m}$ and angular frequency $\omega = %d\,\text{rad/s}$. Compute the phase speed $v = \omega/k$ in m/s. Round to 2 decimal places.`, k, omega),
			ans,
			fmt.Sprintf(`For the phase $kx - \omega t$, a point of constant phase satisfies $dx/dt = \omega/k$. Substituting $k = %d\,\text{rad/m}$ and $\omega = %d\,\text{rad/s}$ gives $v = %d/%d = %s$ m/s.`, k, omega, omega, k, ans),
			physicsMeta{
				unit: "m/s", dimension: "L T^-1",
				signConvention: "wave propagates toward +x when the phase is kx - omega t",
				coordinates:    "1D Cartesian x with transverse displacement y",
				modelValidity:  "linear nondispersive wave with constant real k and omega",
				limitingCase:   "v scales as omega at fixed k and as 1/k at fixed omega",
			},
			map[string]string{"k_radm": strconv.Itoa(k), "omega_rads": strconv.Itoa(omega)},
		)
	case 2:
		tension := randRange(10, 500)
		mu := randRange(1, 50)
		v := math.Sqrt(float64(tension) / (float64(mu) * 1e-3))
		ans := fmt2(v)
		return makeProblem("wave_travel_string", kp,
			fmt.Sprintf(`A taut string carries transverse waves under tension $T = %d\,\text{N}$ and has linear mass density $\mu = %d\,\text{g/m}$. Compute the phase speed $v = \sqrt{T/\mu}$ in m/s. Round to 2 decimal places.`, tension, mu),
			ans,
			fmt.Sprintf(`Convert $\mu = %d\,\text{g/m}$ to %s kg/m. Then $v = \sqrt{%d/%s} = %s$ m/s.`, mu, fmt2(float64(mu)*1e-3), tension, fmt2(float64(mu)*1e-3), ans),
			physicsMeta{
				unit: "m/s", dimension: "L T^-1",
				signConvention: "speed magnitude independent of propagation direction along the string",
				coordinates:    "1D string coordinate x with transverse displacement y",
				modelValidity:  "small-amplitude transverse waves on a uniform flexible string",
				limitingCase:   "v -> 0 as T -> 0; increases without bound as mu -> 0",
			},
			map[string]string{"T_N": strconv.Itoa(tension), "mu_gm": strconv.Itoa(mu)},
		)
	default:
		mu := randRange(1, 30)
		tension := randRange(20, 300)
		omega := randRange(10, 150)
		amp := randRange(1, 15)
		v := math.Sqrt(float64(tension) / (float64(mu) * 1e-3))
		power := 0.5 * (float64(mu) * 1e-3) * v * float64(omega*omega) * math.Pow(float64(amp)/100.0, 2)
		ans := fmt2(power)
		return makeProblem("wave_travel_power", kp,
			fmt.Sprintf(`A taut string has linear mass density $\mu = %d\,\text{g/m}$, tension $T = %d\,\text{N}$ and carries a harmonic wave of angular frequency $\omega = %d\,\text{rad/s}$ and amplitude $A = %d\,\text{cm}$. Compute the time-averaged power transmitted along the string in watts. Round to 2 decimal places.`, mu, tension, omega, amp),
			ans,
			fmt.Sprintf(`The string speed is $v = \sqrt{T/\mu} = %s$ m/s. The average power is $P = \frac{1}{2}\mu v \omega^2 A^2 = %s$ W for $A = %s$ m.`, fmt2(v), ans, fmt2(float64(amp)/100.0)),
			physicsMeta{
				unit: "W", dimension: "M L^2 T^-3",
				signConvention: "positive power transported in the direction of traveling-wave propagation",
				coordinates:    "1D string coordinate x with transverse displacement y",
				modelValidity:  "small-amplitude harmonic traveling wave on a uniform string",
				limitingCase:   "P -> 0 as amplitude or frequency tends to zero; P scales as omega^2 A^2",
			},
			map[string]string{"mu_gm": strconv.Itoa(mu), "T_N": strconv.Itoa(tension), "omega_rads": strconv.Itoa(omega), "A_cm": strconv.Itoa(amp)},
		)
	}
}

func genStandingWaves(kp int) generator.Problem {
	switch kp {
	case 1:
		amp := randRange(1, 30)
		omega := randRange(10, 200)
		vmax := 2.0 * (float64(amp) / 100.0) * float64(omega)
		ans := fmt2(vmax)
		return makeProblem("standing_antinode_speed", kp,
			fmt.Sprintf(`A standing wave on a string has the form $y(x,t) = 2A\sin(kx)\cos(\omega t)$ with $A = %d\,\text{cm}$ and angular frequency $\omega = %d\,\text{rad/s}$. Compute the maximum transverse speed at an antinode in m/s. Round to 2 decimal places.`, amp, omega),
			ans,
			fmt.Sprintf(`At an antinode $\sin(kx) = \pm 1$, so the standing-wave amplitude there is $2A = %s$ m. Its transverse velocity is $\partial y/\partial t = -2A\omega\sin(\omega t)$, whose magnitude peaks at $2A\omega = %s$ m/s.`, fmt2(2*float64(amp)/100.0), ans),
			physicsMeta{
				unit: "m/s", dimension: "L T^-1",
				signConvention: "speed magnitude at an antinode; instantaneous velocity alternates sign with cos(omega t)",
				coordinates:    "1D string coordinate x with nodes fixed in space",
				modelValidity:  "small-amplitude standing wave formed by equal counter-propagating waves",
				limitingCase:   "v_max -> 0 as omega -> 0; nodes have zero transverse speed",
			},
			map[string]string{"A_cm": strconv.Itoa(amp), "omega_rads": strconv.Itoa(omega)},
		)
	case 2:
		n := randRange(1, 8)
		lengthCm := randRange(20, 200)
		tension := randRange(20, 300)
		mu := randRange(1, 30)
		v := math.Sqrt(float64(tension) / (float64(mu) * 1e-3))
		freq := float64(n) * v / (2.0 * float64(lengthCm) / 100.0)
		ans := fmt2(freq)
		return makeProblem("standing_string_freq", kp,
			fmt.Sprintf(`A string of length $L = %d\,\text{cm}$ is fixed at both ends, has linear mass density $\mu = %d\,\text{g/m}$ and is held under tension $T = %d\,\text{N}$. Compute the frequency of its $n = %d$ harmonic in Hz. Round to 2 decimal places.`, lengthCm, mu, tension, n),
			ans,
			fmt.Sprintf(`The wave speed is $v = \sqrt{T/\mu} = %s$ m/s. Fixed ends require $\lambda_n = 2L/n$, so $f_n = nv/(2L) = %d(%s)/(2 \times %s) = %s$ Hz.`, fmt2(v), n, fmt2(v), fmt2(float64(lengthCm)/100.0), ans),
			physicsMeta{
				unit: "Hz", dimension: "T^-1",
				signConvention: "positive harmonic frequency for fixed-end boundary conditions",
				coordinates:    "1D string of length L with fixed endpoints at x = 0 and x = L",
				modelValidity:  "ideal flexible string with fixed ends and uniform tension",
				limitingCase:   "f_n proportional to n; fundamental f_1 = v/(2L)",
			},
			map[string]string{"n": strconv.Itoa(n), "L_cm": strconv.Itoa(lengthCm), "T_N": strconv.Itoa(tension), "mu_gm": strconv.Itoa(mu)},
		)
	default:
		m := randRange(1, 5)
		v := randRange(300, 500)
		lengthCm := randRange(20, 200)
		freq := float64(2*m-1) * float64(v) / (4.0 * float64(lengthCm) / 100.0)
		ans := fmt2(freq)
		return makeProblem("standing_pipe_freq", kp,
			fmt.Sprintf(`An acoustic pipe of length $L = %d\,\text{cm}$ is closed at one end and open at the other. Sound travels at $v = %d\,\text{m/s}$. Compute the frequency of resonance $m = %d$ in Hz. Round to 2 decimal places.`, lengthCm, v, m),
			ans,
			fmt.Sprintf(`A closed-open pipe supports odd quarter-wavelength resonances with $\lambda_m = 4L/(2m-1)$. Hence $f_m = (2m-1)v/(4L) = %d(%d)/(4 \times %s) = %s$ Hz.`, 2*m-1, v, fmt2(float64(lengthCm)/100.0), ans),
			physicsMeta{
				unit: "Hz", dimension: "T^-1",
				signConvention: "positive frequency for odd harmonics 1, 3, 5, ... in a closed-open pipe",
				coordinates:    "1D pipe axis with rigid displacement node at the closed end",
				modelValidity:  "lossless plane acoustic wave in an ideal pipe with small cross section",
				limitingCase:   "frequencies are odd multiples of the fundamental v/(4L)",
			},
			map[string]string{"m": strconv.Itoa(m), "v_ms": strconv.Itoa(v), "L_cm": strconv.Itoa(lengthCm)},
		)
	}
}

func genSuperpositionBeats(kp int) generator.Problem {
	switch kp {
	case 1:
		a1 := randRange(1, 20)
		a2 := randRange(1, 20)
		phi := randRange(10, 350)
		res := math.Sqrt(float64(a1*a1+a2*a2) + 2*float64(a1*a2)*math.Cos(deg2rad(float64(phi))))
		ans := fmt2(res)
		return makeProblem("beats_phasor", kp,
			fmt.Sprintf(`Two coherent oscillations of the same frequency have amplitudes $A_1 = %d\,\text{cm}$ and $A_2 = %d\,\text{cm}$ and a phase difference $\Delta\phi = %d^\circ$. Compute the resultant amplitude in cm. Round to 2 decimal places.`, a1, a2, phi),
			ans,
			fmt.Sprintf(`Phasor addition gives $A_{\text{res}} = \sqrt{A_1^2 + A_2^2 + 2A_1A_2\cos\Delta\phi}$. Substituting gives $\sqrt{%d + %d + 2(%d)(%d)\cos %d^\circ} = %s$ cm.`, a1*a1, a2*a2, a1, a2, phi, ans),
			physicsMeta{
				unit: "cm", dimension: "L",
				signConvention: "positive resultant amplitude; phase difference measured modulo 2pi",
				coordinates:    "phasor plane with relative angle delta phi",
				modelValidity:  "superposition of two linear coherent waves of identical frequency",
				limitingCase:   "A_res = A1 + A2 at delta phi = 0 and |A1 - A2| at delta phi = pi",
			},
			map[string]string{"A1_cm": strconv.Itoa(a1), "A2_cm": strconv.Itoa(a2), "dphi_deg": strconv.Itoa(phi)},
		)
	case 2:
		f1 := randRange(200, 1000)
		f2 := randRange(200, 1000)
		for f1 == f2 {
			f2 = randRange(200, 1000)
		}
		beat := f1 - f2
		if beat < 0 {
			beat = -beat
		}
		ans := strconv.Itoa(beat)
		return makeProblem("beats_beat_freq", kp,
			fmt.Sprintf(`Two acoustic tones of frequencies $f_1 = %d\,\text{Hz}$ and $f_2 = %d\,\text{Hz}$ sound together at the same location. Compute the beat frequency in Hz. Enter an integer.`, f1, f2),
			ans,
			fmt.Sprintf(`The beat frequency is the magnitude of the difference: $f_{\text{beat}} = |f_1 - f_2| = |%d - %d| = %s$ Hz. The carrier frequency is their average.`, f1, f2, ans),
			physicsMeta{
				unit: "Hz", dimension: "T^-1",
				signConvention: "positive beat frequency equal to magnitude of frequency difference",
				coordinates:    "single observation point where both waves superpose",
				modelValidity:  "linear acoustic superposition of two pure tones with comparable amplitudes",
				limitingCase:   "beat frequency approaches zero as f1 approaches f2",
			},
			map[string]string{"f1_Hz": strconv.Itoa(f1), "f2_Hz": strconv.Itoa(f2)},
		)
	default:
		drMm := randRange(1, 50)
		lambdaMm := randRange(2, 50)
		raw := 360.0 * float64(drMm) / float64(lambdaMm)
		phase := math.Mod(raw, 360.0)
		if phase < 0 {
			phase += 360.0
		}
		ans := fmt2(phase)
		return makeProblem("beats_phase", kp,
			fmt.Sprintf(`Two coherent waves of wavelength $\lambda = %d\,\text{mm}$ arrive at a detector with a geometric path-length difference $\Delta r = %d\,\text{mm}$. Compute the phase difference in degrees reduced to $[0^\circ, 360^\circ)$. Round to 2 decimal places.`, lambdaMm, drMm),
			ans,
			fmt.Sprintf(`The phase difference is $\Delta\phi = 2\pi\Delta r/\lambda$. In degrees this is $360^\circ(%d)/(%d) = %s^\circ$ after reduction modulo $360^\circ$.`, drMm, lambdaMm, ans),
			physicsMeta{
				unit: "deg", dimension: "1 (angle)",
				signConvention: "phase advanced by the longer path, reduced modulo 360 degrees",
				coordinates:    "two source paths meeting at a common detector",
				modelValidity:  "monochromatic coherent waves in a uniform medium",
				limitingCase:   "delta phi = 0 for delta r = 0 and multiples of lambda; 180 degrees at half-integer wavelengths",
			},
			map[string]string{"dr_mm": strconv.Itoa(drMm), "lambda_mm": strconv.Itoa(lambdaMm)},
		)
	}
}

func genDopplerEffect(kp int) generator.Problem {
	switch kp {
	case 1:
		fs := randRange(200, 2000)
		v := randRange(330, 360)
		vs := randRange(5, 120)
		for float64(vs) >= 0.8*float64(v) {
			vs = randRange(5, 120)
		}
		fo := float64(fs) * float64(v) / (float64(v) - float64(vs))
		ans := fmt2(fo)
		return makeProblem("doppler_acoustic", kp,
			fmt.Sprintf(`A stationary observer hears sound in air moving at $v = %d\,\text{m/s}$ from a source emitting at $f_s = %d\,\text{Hz}$. The source approaches the observer at $v_s = %d\,\text{m/s}$ with the medium at rest. Compute the observed frequency in Hz. Round to 2 decimal places.`, v, fs, vs),
			ans,
			fmt.Sprintf(`For an approaching source the observed frequency is $f_o = f_s v/(v - v_s) = (%d)(%d)/(%d - %d) = %s$ Hz. The wavelength ahead of the source is compressed.`, fs, v, v, vs, ans),
			physicsMeta{
				unit: "Hz", dimension: "T^-1",
				signConvention: "positive source speed toward the observer increases observed frequency",
				coordinates:    "1D line from source to observer in the rest frame of the air",
				modelValidity:  "classical acoustic Doppler shift with subsonic source motion",
				limitingCase:   "f_o approaches f_s as v_s -> 0; diverges as v_s approaches v",
			},
			map[string]string{"f_s_Hz": strconv.Itoa(fs), "v_ms": strconv.Itoa(v), "v_s_ms": strconv.Itoa(vs)},
		)
	case 2:
		fs := randRange(100, 2000)
		beta := fmtDec(randRange(20, 80), 2)
		b, _ := strconv.ParseFloat(beta, 64)
		fo := float64(fs) * math.Sqrt((1.0-b)/(1.0+b))
		ans := fmt2(fo)
		return makeProblem("doppler_rel", kp,
			fmt.Sprintf(`A distant source emits light at $f_s = %d\,\text{MHz}$ in its rest frame and recedes from an observer at speed $v = %s c$. Compute the observed frequency in MHz. Round to 2 decimal places.`, fs, beta),
			ans,
			fmt.Sprintf(`The relativistic longitudinal recession shift is $f_o = f_s\sqrt{(1-\beta)/(1+\beta)}$ with $\beta = %s$. This gives $%d\sqrt{(1-%s)/(1+%s)} = %s$ MHz.`, beta, fs, beta, beta, ans),
			physicsMeta{
				unit: "MHz", dimension: "T^-1",
				signConvention: "recession (beta > 0) redshifts the frequency; approach would blueshift",
				coordinates:    "collinear source and observer in relative motion along the line of sight",
				modelValidity:  "special-relativistic Doppler shift in flat spacetime",
				limitingCase:   "f_o approaches 0 as beta approaches 1; f_o approaches f_s as beta approaches 0",
			},
			map[string]string{"f_s_MHz": strconv.Itoa(fs), "beta": beta},
		)
	default:
		fs := randRange(100, 1000)
		beta := fmtDec(randRange(20, 80), 2)
		b, _ := strconv.ParseFloat(beta, 64)
		fo := float64(fs) * math.Sqrt(1.0-b*b)
		ans := fmt2(fo)
		return makeProblem("doppler_transverse", kp,
			fmt.Sprintf(`A source emits radiation at $f_s = %d\,\text{THz}$ in its rest frame. An observer measures the frequency while moving transversely to the line of sight at speed $v = %s c$. Compute the observed frequency in THz. Round to 2 decimal places.`, fs, beta),
			ans,
			fmt.Sprintf(`Transverse motion produces only the time-dilation redshift $f_o = f_s\sqrt{1-\beta^2} = %d\sqrt{1-(%s)^2} = %s$ THz.`, fs, beta, ans),
			physicsMeta{
				unit: "THz", dimension: "T^-1",
				signConvention: "transverse Doppler shift is always a redshift; frequency decreases with beta",
				coordinates:    "observer velocity perpendicular to the photon propagation line",
				modelValidity:  "special-relativistic transverse Doppler effect with time dilation",
				limitingCase:   "f_o approaches f_s as beta -> 0; f_o -> 0 as beta -> 1",
			},
			map[string]string{"f_s_THz": strconv.Itoa(fs), "beta": beta},
		)
	}
}

func genPhaseGroupVelocity(kp int) generator.Problem {
	switch kp {
	case 1:
		alpha := randRange(2, 15)
		k := randRange(1, 12)
		p := randRange(2, 4)
		omega := alpha * intPow(k, p)
		ans := strconv.Itoa(omega)
		return makeProblem("pg_disp_omega", kp,
			fmt.Sprintf(`A medium has the power-law dispersion relation $\omega(k) = A k^p$ with amplitude $A = %d$ in consistent SI units, wavenumber $k = %d\,\text{rad/m}$ and exponent $p = %d$. Compute the angular frequency $\omega$ in rad/s. Enter an integer.`, alpha, k, p),
			ans,
			fmt.Sprintf(`Substitute directly: $\omega = %d \times %d^%d = %s$ rad/s. The dispersion is nonlinear because $p \neq 1$, so phase and group velocities differ.`, alpha, k, p, ans),
			physicsMeta{
				unit: "rad/s", dimension: "L^(p-1) T^-1",
				signConvention: "positive angular frequency for positive k and positive A",
				coordinates:    "1D propagation coordinate with real wavenumber k > 0",
				modelValidity:  "power-law dispersion relation with p > 1 describing a dispersive medium",
				limitingCase:   "p = 1 gives a nondispersive linear relation; p > 1 gives curved omega(k)",
			},
			map[string]string{"A": strconv.Itoa(alpha), "k_radm": strconv.Itoa(k), "p": strconv.Itoa(p)},
		)
	case 2:
		wc := randRange(1, 20)
		k := randRange(1, 15)
		wcSI := float64(wc) * 1e9
		omega := math.Sqrt(wcSI*wcSI + constC*constC*float64(k*k))
		vg := constC * constC * float64(k) / omega
		ans := fmt2(vg / 1e8)
		return makeProblem("pg_group_velocity", kp,
			fmt.Sprintf(`A waveguide mode has the dispersion relation $\omega(k) = \sqrt{\omega_c^2 + c^2 k^2}$ with cutoff frequency $\omega_c = %d \times 10^9\,\text{rad/s}$ and $k = %d\,\text{rad/m}$. Compute the group velocity $v_g = d\omega/dk$ in units of $10^8\,\text{m/s}$. Round to 2 decimal places.`, wc, k),
			ans,
			fmt.Sprintf(`Differentiating gives $v_g = c^2 k/\sqrt{\omega_c^2 + c^2 k^2}$. With $\omega_c = %d \times 10^9\,\text{rad/s}$ and $k = %d\,\text{rad/m}$, $v_g = %s \times 10^8$ m/s.`, wc, k, ans),
			physicsMeta{
				unit: "10^8 m/s", dimension: "L T^-1",
				signConvention: "positive group velocity along the propagation direction for k > 0",
				coordinates:    "1D waveguide axis with transverse cutoff parameter omega_c",
				modelValidity:  "lossless waveguide or plasma dispersion above cutoff",
				limitingCase:   "v_g -> 0 at cutoff omega = omega_c; v_g -> c for omega >> omega_c",
			},
			map[string]string{"omega_c_1e9": strconv.Itoa(wc), "k_radm": strconv.Itoa(k)},
		)
	default:
		n0 := fmtDec(randRange(140, 180), 2)
		b := fmtDec(randRange(1, 9), 2)
		lambda := fmtDec(randRange(40, 150), 2)
		n0f, _ := strconv.ParseFloat(n0, 64)
		bf, _ := strconv.ParseFloat(b, 64)
		lf, _ := strconv.ParseFloat(lambda, 64)
		ng := n0f + 3.0*bf/(lf*lf)
		ans := fmt2(ng)
		return makeProblem("pg_group_index", kp,
			fmt.Sprintf(`A transparent medium has refractive index $n(\lambda) = n_0 + B/\lambda^2$ with $n_0 = %s$, $B = %s\,\mu\text{m}^2$ and wavelength $\lambda = %s\,\mu\text{m}$ in vacuum. Compute the group index $n_g = n - \lambda\,dn/d\lambda$. Round to 2 decimal places.`, n0, b, lambda),
			ans,
			fmt.Sprintf(`Here $dn/d\lambda = -2B/\lambda^3$, so $n_g = n_0 + 3B/\lambda^2 = %s + 3(%s)/(%s)^2 = %s$.`, n0, b, lambda, ans),
			physicsMeta{
				unit: "1 (dimensionless)", dimension: "1",
				signConvention: "normal dispersion with B > 0 gives n_g > n; positive group index",
				coordinates:    "vacuum wavelength lambda as the independent spectral variable",
				modelValidity:  "transparent optical medium far from absorption resonances",
				limitingCase:   "n_g approaches n_0 as lambda -> infinity; n_g = n when dn/dlambda = 0",
			},
			map[string]string{"n0": n0, "B_um2": b, "lambda_um": lambda},
		)
	}
}

func genGeometricOptics(kp int) generator.Problem {
	switch kp {
	case 1:
		n1 := fmtDec(randRange(150, 200), 2)
		n2 := fmtDec(randRange(100, 145), 2)
		n1f, _ := strconv.ParseFloat(n1, 64)
		n2f, _ := strconv.ParseFloat(n2, 64)
		for n1f <= n2f {
			n1 = fmtDec(randRange(150, 200), 2)
			n1f, _ = strconv.ParseFloat(n1, 64)
		}
		theta := rad2deg(math.Asin(n2f / n1f))
		ans := fmt2(theta)
		return makeProblem("go_snell_critical", kp,
			fmt.Sprintf(`Light travels from a medium of refractive index $n_1 = %s$ toward a medium of refractive index $n_2 = %s$. Compute the critical angle for total internal reflection in degrees. Round to 2 decimal places.`, n1, n2),
			ans,
			fmt.Sprintf(`Total internal reflection begins when the refracted angle reaches $90^\circ$, so $\sin\theta_c = n_2/n_1 = %s/%s$. Thus $\theta_c = \arcsin(%s) = %s^\circ$.`, n2, n1, fmt2(n2f/n1f), ans),
			physicsMeta{
				unit: "deg", dimension: "1 (angle)",
				signConvention: "critical angle measured from the normal in the higher-index medium",
				coordinates:    "planar dielectric interface with incident and transmitted rays in one plane",
				modelValidity:  "geometric optics with n1 > n2 and lossless isotropic media",
				limitingCase:   "theta_c = 90 degrees when n1 = n2; theta_c -> 0 as n2/n1 -> 0",
			},
			map[string]string{"n1": n1, "n2": n2},
		)
	case 2:
		f := randRange(5, 60)
		so := randRange(10, 200)
		for so == f {
			so = randRange(10, 200)
		}
		si := float64(f*so) / float64(so-f)
		ans := fmt2(si)
		return makeProblem("go_lens_image", kp,
			fmt.Sprintf(`A thin converging lens has focal length $f = %d\,\text{cm}$. An object stands on the principal axis at distance $s_o = %d\,\text{cm}$ from the lens. Compute the image distance $s_i$ in cm using the Gaussian sign convention $1/s_o + 1/s_i = 1/f$. Round to 2 decimal places.`, f, so),
			ans,
			fmt.Sprintf(`Solve $1/s_i = 1/f - 1/s_o$ to get $s_i = fs_o/(s_o - f) = (%d)(%d)/(%d - %d) = %s$ cm.`, f, so, so, f, ans),
			physicsMeta{
				unit: "cm", dimension: "L",
				signConvention: "real object distance positive and real image distance positive for a converging lens",
				coordinates:    "paraxial principal axis with distances measured from the lens plane",
				modelValidity:  "thin paraxial lens in air with small aperture angles",
				limitingCase:   "s_i -> f as s_o -> infinity; image moves to infinity as s_o -> f",
			},
			map[string]string{"f_cm": strconv.Itoa(f), "so_cm": strconv.Itoa(so)},
		)
	default:
		f1 := randRange(10, 100)
		f2 := randRange(10, 100)
		power := 100.0/float64(f1) + 100.0/float64(f2)
		ans := fmt2(power)
		return makeProblem("go_power", kp,
			fmt.Sprintf(`Two thin lenses in contact in air have focal lengths $f_1 = %d\,\text{cm}$ and $f_2 = %d\,\text{cm}$. Compute the combined optical power in diopters using $P = P_1 + P_2$. Round to 2 decimal places.`, f1, f2),
			ans,
			fmt.Sprintf(`Convert each focal length to meters and add the dioptric powers: $P = 100/%d + 100/%d = %s$ D. The equivalent focal length is $100/P$ cm.`, f1, f2, ans),
			physicsMeta{
				unit: "diopter (1/m)", dimension: "L^-1",
				signConvention: "positive power for converging lenses in contact",
				coordinates:    "common optical axis with negligibly thin lenses touching",
				modelValidity:  "paraxial thin lenses in air with zero separation",
				limitingCase:   "P = 0 if a converging and diverging lens have equal and opposite power",
			},
			map[string]string{"f1_cm": strconv.Itoa(f1), "f2_cm": strconv.Itoa(f2)},
		)
	}
}

func genDoubleSlit(kp int) generator.Problem {
	switch kp {
	case 1:
		lambda := randRange(400, 700)
		lengthCm := randRange(50, 300)
		dMm := randRange(1, 5)
		dy := float64(lambda) * float64(lengthCm) / float64(dMm) * 1e-5
		ans := fmt2(dy)
		return makeProblem("ds_fringe", kp,
			fmt.Sprintf(`Young's double slit uses light of wavelength $\lambda = %d\,\text{nm}$ with slit separation $d = %d\,\text{mm}$ and a screen at distance $L = %d\,\text{cm}$. Compute the linear fringe spacing $\Delta y = \lambda L/d$ in mm. Round to 2 decimal places.`, lambda, dMm, lengthCm),
			ans,
			fmt.Sprintf(`Use $\Delta y = \lambda L/d$ with $\lambda = %d \times 10^{-9}$ m, $L = %s$ m and $d = %s$ m. This gives $\Delta y = %s$ mm.`, lambda, fmt2(float64(lengthCm)/100.0), fmt2(float64(dMm)/1000.0), ans),
			physicsMeta{
				unit: "mm", dimension: "L",
				signConvention: "adjacent bright fringes on a screen in the paraxial small-angle regime",
				coordinates:    "screen coordinate y perpendicular to the optical axis at distance L",
				modelValidity:  "monochromatic plane-wave illumination with d << L and small angles",
				limitingCase:   "spacing grows linearly with wavelength and screen distance; shrinks as d grows",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "L_cm": strconv.Itoa(lengthCm), "d_mm": strconv.Itoa(dMm)},
		)
	case 2:
		i0 := randRange(1, 20)
		dMm := randRange(1, 5)
		theta := fmtDec(randRange(50, 500), 2)
		lambda := randRange(400, 700)
		th, _ := strconv.ParseFloat(theta, 64)
		beta := math.Pi * float64(dMm) * 1e6 * math.Sin(deg2rad(th)) / float64(lambda)
		intensity := 4.0 * float64(i0) * math.Pow(math.Cos(beta), 2)
		ans := fmt2(intensity)
		return makeProblem("ds_intensity", kp,
			fmt.Sprintf(`Two identical slits each contribute intensity $I_0 = %d\,\text{mW/m}^2$ with separation $d = %d\,\text{mm}$ and wavelength $\lambda = %d\,\text{nm}$. At a small angle $\theta = %s^\circ$ from the axis, compute the total intensity $I = 4I_0\cos^2(\pi d\sin\theta/\lambda)$ in milliwatts per square meter. Round to 2 decimal places.`, i0, dMm, lambda, theta),
			ans,
			fmt.Sprintf(`The phase parameter is $\beta = \pi d\sin\theta/\lambda = %s$ rad. Thus $I = 4(%d)\cos^2(%s) = %s$ milliwatts per square meter.`, fmt2(beta), i0, fmt2(beta), ans),
			physicsMeta{
				unit: "mW/m^2", dimension: "M T^-3",
				signConvention: "intensity positive; constructive maxima at integer multiples of lambda",
				coordinates:    "angular coordinate theta in the far-field plane of the slits",
				modelValidity:  "equal-amplitude coherent monochromatic slits with negligible slit width",
				limitingCase:   "I = 4I0 at constructive interference and I = 0 at destructive interference",
			},
			map[string]string{"I0_mWm2": strconv.Itoa(i0), "d_mm": strconv.Itoa(dMm), "theta_deg": theta, "lambda_nm": strconv.Itoa(lambda)},
		)
	default:
		lambda := randRange(450, 700)
		bandwidth := randRange(1, 40)
		lc := float64(lambda*lambda) / (float64(bandwidth) * 1000.0)
		ans := fmt2(lc)
		return makeProblem("ds_coherence", kp,
			fmt.Sprintf(`A spectral source has center wavelength $\lambda = %d\,\text{nm}$ and spectral bandwidth $\Delta\lambda = %d\,\text{nm}$. Compute its temporal coherence length $L_c = \lambda^2/\Delta\lambda$ in micrometers. Round to 2 decimal places.`, lambda, bandwidth),
			ans,
			fmt.Sprintf(`Square the center wavelength and divide by the bandwidth: $L_c = (%d)^2/(%d) = %s\,\mu\text{m}$, where the nanometer result was converted to micrometers.`, lambda, bandwidth, ans),
			physicsMeta{
				unit: "um", dimension: "L",
				signConvention: "positive coherence length inversely proportional to spectral bandwidth",
				coordinates:    "longitudinal propagation coordinate along the optical path",
				modelValidity:  "quasimonochromatic source with narrow rectangular or Gaussian spectrum",
				limitingCase:   "L_c -> infinity as bandwidth -> 0; fringes vanish beyond L_c",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "dlambda_nm": strconv.Itoa(bandwidth)},
		)
	}
}

func genThinFilms(kp int) generator.Problem {
	switch kp {
	case 1:
		n1 := fmtDec(randRange(100, 180), 2)
		n2 := fmtDec(randRange(100, 180), 2)
		n3 := fmtDec(randRange(100, 180), 2)
		n1f, _ := strconv.ParseFloat(n1, 64)
		n2f, _ := strconv.ParseFloat(n2, 64)
		n3f, _ := strconv.ParseFloat(n3, 64)
		shifts := 0
		if n2f > n1f {
			shifts++
		}
		if n3f > n2f {
			shifts++
		}
		net := shifts % 2
		ans := strconv.Itoa(net)
		return makeProblem("tf_phase_count", kp,
			fmt.Sprintf(`A thin film of index $n_2 = %s$ lies between media of indices $n_1 = %s$ and $n_3 = %s$. Count the reflection phase reversals at the front and back interfaces and compute the net normal-incidence relative phase shift in units of $\pi$, reduced modulo $2\pi$. Enter an integer.`, n2, n1, n3),
			ans,
			fmt.Sprintf(`Reflection adds a $\pi$ shift when light strikes from lower to higher index. Here the front interface contributes %d shift and the back interface contributes %d shift, whose parity modulo 2 is %s.`, boolToInt(n2f > n1f), boolToInt(n3f > n2f), ans),
			physicsMeta{
				unit: "pi radians", dimension: "1 (angle)",
				signConvention: "0 means in-phase reflected waves and 1 means a net pi inversion",
				coordinates:    "normal incidence on a planar film with air or dielectric media on both sides",
				modelValidity:  "isotropic nonabsorbing dielectric interfaces in the visible spectrum",
				limitingCase:   "an ultrathin film with equal outer indices has net pi shift and appears dark in reflection",
			},
			map[string]string{"n1": n1, "n2": n2, "n3": n3},
		)
	case 2:
		lambda := randRange(400, 700)
		n2 := fmtDec(randRange(120, 165), 2)
		n2f, _ := strconv.ParseFloat(n2, 64)
		tmin := float64(lambda) / (4.0 * n2f)
		ans := fmt2(tmin)
		return makeProblem("tf_quarter_wave", kp,
			fmt.Sprintf(`A quarter-wave antireflection coating of refractive index $n_2 = %s$ is designed for normal-incidence light of vacuum wavelength $\lambda = %d\,\text{nm}$. Compute the minimum film thickness in nm. Round to 2 decimal places.`, n2, lambda),
			ans,
			fmt.Sprintf(`A quarter-wave layer satisfies $n_2 t = \lambda/4$, so $t = \lambda/(4n_2) = %d/[4(%s)] = %s$ nm.`, lambda, n2, ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "positive optical thickness with a quarter-wave phase delay in the film",
				coordinates:    "film thickness coordinate normal to planar dielectric interfaces",
				modelValidity:  "normal-incidence nonabsorbing quarter-wave layer with ideal index matching",
				limitingCase:   "thickness shrinks as index or design wavelength decreases; t -> 0 as lambda -> 0",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "n2": n2},
		)
	default:
		lambda := randRange(400, 700)
		alpha := randRange(2, 50)
		dx := float64(lambda) / (2.0 * float64(alpha))
		ans := fmt2(dx)
		return makeProblem("tf_wedge", kp,
			fmt.Sprintf(`A wedge-shaped air film between glass plates has small angle $\alpha = %d\,\text{mrad}$ and is illuminated at normal incidence with light of wavelength $\lambda = %d\,\text{nm}$. Compute the fringe spacing $\Delta x = \lambda/(2\alpha)$ along the wedge in micrometers. Round to 2 decimal places.`, alpha, lambda),
			ans,
			fmt.Sprintf(`Adjacent bright fringes differ in air-film thickness by $\lambda/2$, corresponding to $\Delta x = \lambda/(2\alpha)$. With $\alpha = %d \times 10^{-3}$ rad and $\lambda = %d$ nm this gives %s $\mu\text{m}$.`, alpha, lambda, ans),
			physicsMeta{
				unit: "um", dimension: "L",
				signConvention: "positive fringe spacing along the wedge slope with normal illumination",
				coordinates:    "lateral coordinate x along the wedge apex direction",
				modelValidity:  "small wedge angle with slowly varying air-film thickness and normal incidence",
				limitingCase:   "fringe spacing diverges as alpha -> 0 and narrows as wavelength shrinks",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "alpha_mrad": strconv.Itoa(alpha)},
		)
	}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func genFraunhoferDiffraction(kp int) generator.Problem {
	switch kp {
	case 1:
		m := randRange(1, 4)
		lambda := randRange(400, 700)
		lengthCm := randRange(50, 300)
		aUm := randRange(20, 200)
		y := float64(m) * float64(lambda) * float64(lengthCm) / float64(aUm) * 0.01
		ans := fmt2(y)
		return makeProblem("fd_single_min", kp,
			fmt.Sprintf(`A single slit of width $a = %d\,\mu\text{m}$ is illuminated by light of wavelength $\lambda = %d\,\text{nm}$ and the diffraction pattern is observed on a screen at $L = %d\,\text{cm}$. Compute the distance from the central axis to the $m = %d$ dark minimum in mm using $y_m = m\lambda L/a$. Round to 2 decimal places.`, aUm, lambda, lengthCm, m),
			ans,
			fmt.Sprintf(`For the $m = %d$ minimum $a\sin\theta = m\lambda$. In the small-angle regime $y_m = m\lambda L/a = %d(%d \times 10^{-9})(%s)/(%s) = %s$ mm.`, m, m, lambda, fmt2(float64(lengthCm)/100.0), fmt2(float64(aUm)*1e-6), ans),
			physicsMeta{
				unit: "mm", dimension: "L",
				signConvention: "distance on one side of the central maximum measured from the optical axis",
				coordinates:    "far-field screen coordinate y transverse to the slit axis",
				modelValidity:  "Fraunhofer small-angle limit L >> a^2/lambda with uniform plane illumination",
				limitingCase:   "minima move outward as wavelength or screen distance increases and inward as slit widens",
			},
			map[string]string{"m": strconv.Itoa(m), "lambda_nm": strconv.Itoa(lambda), "L_cm": strconv.Itoa(lengthCm), "a_um": strconv.Itoa(aUm)},
		)
	case 2:
		aUm := randRange(20, 200)
		theta := fmtDec(randRange(50, 500), 2)
		lambda := randRange(400, 700)
		th, _ := strconv.ParseFloat(theta, 64)
		beta := math.Pi * float64(aUm) * 1000.0 * math.Sin(deg2rad(th)) / float64(lambda)
		ratio := math.Pow(math.Sin(beta)/beta, 2)
		ans := fmt2(ratio * 100.0)
		return makeProblem("fd_single_intensity", kp,
			fmt.Sprintf(`A single slit of width $a = %d\,\mu\text{m}$ is illuminated with light of wavelength $\lambda = %d\,\text{nm}$. At angle $\theta = %s^\circ$ from the central axis compute the Fraunhofer intensity relative to the central maximum, $(\sin\beta/\beta)^2$, as a percentage. Round to 2 decimal places.`, aUm, lambda, theta),
			ans,
			fmt.Sprintf(`Compute $\beta = \pi a\sin\theta/\lambda = %s$ rad. Then the relative intensity is $(\sin\beta/\beta)^2 = %s$ which is %s percent of the central peak.`, fmt2(beta), fmt2(ratio), ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "nonnegative relative intensity normalized to the central maximum",
				coordinates:    "angular coordinate theta in the far-field plane of the slit",
				modelValidity:  "uniformly illuminated single rectangular slit in the Fraunhofer regime",
				limitingCase:   "ratio -> 1 as theta -> 0 and vanishes at beta = m pi",
			},
			map[string]string{"a_um": strconv.Itoa(aUm), "theta_deg": theta, "lambda_nm": strconv.Itoa(lambda)},
		)
	default:
		m := randRange(1, 4)
		N := randRange(200, 5000)
		lambda := randRange(400, 700)
		deltaPm := float64(lambda) * 1000.0 / float64(m*N)
		ans := fmt2(deltaPm)
		return makeProblem("fd_grating_res", kp,
			fmt.Sprintf(`A diffraction grating with $N = %d$ slits is used in order $m = %d$ at wavelength $\lambda = %d\,\text{nm}$. Compute the minimum resolvable wavelength separation $\Delta\lambda = \lambda/(mN)$ in pm. Round to 2 decimal places.`, N, m, lambda),
			ans,
			fmt.Sprintf(`The chromatic resolving power is $R = mN = %d(%d)$. The resolving limit is $\Delta\lambda = \lambda/R = %d\,\text{nm}/%d = %s$ pm.`, m, N, lambda, m*N, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "positive wavelength separation at the Rayleigh resolution limit",
				coordinates:    "spectral wavelength axis at fixed diffraction order and angle",
				modelValidity:  "uniformly illuminated grating with N identical slits in high resolving order",
				limitingCase:   "Delta lambda shrinks as N or order m grows; resolution improves with longer baseline",
			},
			map[string]string{"m": strconv.Itoa(m), "N": strconv.Itoa(N), "lambda_nm": strconv.Itoa(lambda)},
		)
	}
}

func genRayleighResolution(kp int) generator.Problem {
	switch kp {
	case 1:
		lambda := randRange(400, 700)
		diameter := randRange(5, 100)
		theta := 1.22 * float64(lambda) / float64(diameter)
		ans := fmt2(theta)
		return makeProblem("ray_airy", kp,
			fmt.Sprintf(`A circular aperture of diameter $D = %d\,\text{mm}$ is illuminated with light of wavelength $\lambda = %d\,\text{nm}$. Compute the Airy disk angular radius $\theta_1 = 1.22\lambda/D$ in microradians. Round to 2 decimal places.`, diameter, lambda),
			ans,
			fmt.Sprintf(`Substitute $\lambda = %d \times 10^{-9}$ m and $D = %s$ m. Then $\theta_1 = 1.22(%d \times 10^{-9})/(%s) = %s \times 10^{-6}$ rad which is %s $\mu\text{rad}$.`, lambda, fmt2(float64(diameter)/1000.0), lambda, fmt2(float64(diameter)/1000.0), ans, ans),
			physicsMeta{
				unit: "urad", dimension: "1 (angle)",
				signConvention: "positive angular radius from the optical axis to the first Airy dark ring",
				coordinates:    "far-field angular coordinate in the focal plane of a circular aperture",
				modelValidity:  "Fraunhofer diffraction from a uniformly illuminated circular aperture",
				limitingCase:   "Airy angle shrinks as aperture diameter grows and widens with wavelength",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "D_mm": strconv.Itoa(diameter)},
		)
	case 2:
		lambda := randRange(400, 700)
		diameterCm := randRange(2, 50)
		lengthKm := randRange(1, 20)
		sCm := 1.22 * float64(lambda) * float64(lengthKm) / float64(diameterCm) * 0.01
		ans := fmt2(sCm)
		return makeProblem("ray_linear", kp,
			fmt.Sprintf(`An optical system has aperture diameter $D = %d\,\text{cm}$ and observes light of wavelength $\lambda = %d\,\text{nm}$. At target range $L = %d\,\text{km}$ compute the Rayleigh minimum resolvable linear separation $s_{\min} = 1.22\lambda L/D$ in cm. Round to 2 decimal places.`, diameterCm, lambda, lengthKm),
			ans,
			fmt.Sprintf(`Convert $D = %s$ m and $L = %s$ m. The Rayleigh limit is $s_{\min} = 1.22(%d \times 10^{-9})(%s)/(%s) = %s$ cm.`, fmt2(float64(diameterCm)/100.0), fmt2(float64(lengthKm)*1000.0), lambda, fmt2(float64(lengthKm)*1000.0), fmt2(float64(diameterCm)/100.0), ans),
			physicsMeta{
				unit: "cm", dimension: "L",
				signConvention: "minimum center-to-center separation of two equal incoherent point sources",
				coordinates:    "transverse target plane at distance L from the aperture",
				modelValidity:  "far-field incoherent imaging at the Rayleigh criterion with circular aperture",
				limitingCase:   "separation shrinks with larger aperture or shorter wavelength and grows linearly with range",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "D_cm": strconv.Itoa(diameterCm), "L_km": strconv.Itoa(lengthKm)},
		)
	default:
		lambda := randRange(400, 700)
		n := fmtDec(randRange(100, 152), 2)
		alpha := randRange(30, 75)
		nf, _ := strconv.ParseFloat(n, 64)
		na := nf * math.Sin(deg2rad(float64(alpha)))
		dmin := 0.61 * float64(lambda) / na
		ans := fmt2(dmin)
		return makeProblem("ray_abbe", kp,
			fmt.Sprintf(`A microscope objective operates in immersion medium of refractive index $n = %s$ with half-angle $\alpha = %d^\circ$ and illumination wavelength $\lambda = %d\,\text{nm}$ in vacuum. Compute the Abbe minimum resolvable spacing $d_{\min} = 0.61\lambda/(n\sin\alpha)$ in nm. Round to 2 decimal places.`, n, alpha, lambda),
			ans,
			fmt.Sprintf(`The numerical aperture is $NA = n\sin\alpha = (%s)\sin(%d^\circ) = %s$. Then $d_{\min} = 0.61(%d)/%s = %s$ nm.`, n, alpha, fmt2(na), lambda, fmt2(na), ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "positive minimum resolvable lateral spacing in specimen space",
				coordinates:    "specimen plane perpendicular to the microscope optical axis",
				modelValidity:  "Abbe diffraction limit for an incoherent circular microscope pupil",
				limitingCase:   "resolution improves with shorter wavelength or larger numerical aperture",
			},
			map[string]string{"lambda_nm": strconv.Itoa(lambda), "n": n, "alpha_deg": strconv.Itoa(alpha)},
		)
	}
}
