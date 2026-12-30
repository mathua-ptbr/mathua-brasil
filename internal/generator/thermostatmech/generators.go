// Package thermostatmech generates the Wave 19 Thermodynamics and Statistical Mechanics domain.
// Every family computes a numeric thermal or statistical physics quantity so the numeric grader
// can verify every answer and publish complete physical metadata in Facts.

package thermostatmech

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

const (
	gasR = 8.314 // J/(mol*K)
)

type kpFunc func(conceptID string, kp int) generator.Problem

type waveGen struct {
	id    string
	label string
	kps   [3]kpFunc
}

type physMeta struct {
	unit           string
	dimension      string
	signConvention string
	coordinates    string
	modelValidity  string
	limitingCase   string
}

var waveConcepts = []waveGen{
	// Subdomain 1: thermo.laws
	{id: "thermo.laws.zeroth_temperature", label: "Equilíbrio térmico e a lei zero", kps: [3]kpFunc{genZerothKP1, genZerothKP2, genZerothKP3}},
	{id: "thermo.laws.ideal_gas", label: "Equação de estado do gás ideal", kps: [3]kpFunc{genIdealGasKP1, genIdealGasKP2, genIdealGasKP3}},
	{id: "thermo.laws.van_der_waals", label: "Gases reais e a equação de van der Waals", kps: [3]kpFunc{genVDWKP1, genVDWKP2, genVDWKP3}},
	{id: "thermo.laws.quasistatic_work", label: "Trabalho quase-estático e diagramas indicadores", kps: [3]kpFunc{genQuasistaticWorkKP1, genQuasistaticWorkKP2, genQuasistaticWorkKP3}},
	{id: "thermo.laws.heat_first_law", label: "Calor, energia interna e a primeira lei", kps: [3]kpFunc{genFirstLawKP1, genFirstLawKP2, genFirstLawKP3}},
	{id: "thermo.laws.heat_capacities", label: "Capacidades térmicas a volume e pressão constantes", kps: [3]kpFunc{genHeatCapKP1, genHeatCapKP2, genHeatCapKP3}},
	{id: "thermo.laws.isothermal_process", label: "Processos isotérmicos e trabalho reversível", kps: [3]kpFunc{genIsothermalKP1, genIsothermalKP2, genIsothermalKP3}},
	{id: "thermo.laws.adiabatic_process", label: "Processos adiabáticos e relações politrópicas", kps: [3]kpFunc{genAdiabaticKP1, genAdiabaticKP2, genAdiabaticKP3}},
	{id: "thermo.laws.enthalpy_throttling", label: "Entalpia e estrangulamento de Joule-Thomson", kps: [3]kpFunc{genEnthalpyKP1, genEnthalpyKP2, genEnthalpyKP3}},
	{id: "thermo.laws.heat_transfer_modes", label: "Condução, convecção e difusão térmica", kps: [3]kpFunc{genHeatTransferKP1, genHeatTransferKP2, genHeatTransferKP3}},

	// Subdomain 2: thermo.entropy_engines
	{id: "thermo.ent.second_law", label: "Segunda lei da termodinâmica: Kelvin e Clausius", kps: [3]kpFunc{genSecondLawKP1, genSecondLawKP2, genSecondLawKP3}},
	{id: "thermo.ent.carnot_cycle", label: "Ciclo de Carnot e rendimento reversível", kps: [3]kpFunc{genCarnotKP1, genCarnotKP2, genCarnotKP3}},
	{id: "thermo.ent.refrigerators_pumps", label: "Refrigeradores, bombas de calor e coeficientes de desempenho", kps: [3]kpFunc{genRefrigPumpKP1, genRefrigPumpKP2, genRefrigPumpKP3}},
	{id: "thermo.ent.clausius_theorem", label: "Desigualdade de Clausius e entropia termodinâmica", kps: [3]kpFunc{genClausiusKP1, genClausiusKP2, genClausiusKP3}},
	{id: "thermo.ent.entropy_changes", label: "Cálculo de entropia para gases ideais e mistura", kps: [3]kpFunc{genEntropyChangesKP1, genEntropyChangesKP2, genEntropyChangesKP3}},
	{id: "thermo.ent.irreversibility_exergy", label: "Produção de entropia irreversível e trabalho perdido", kps: [3]kpFunc{genExergyKP1, genExergyKP2, genExergyKP3}},
	{id: "thermo.ent.fundamental_relation", label: "Identidade termodinâmica fundamental", kps: [3]kpFunc{genFundRelKP1, genFundRelKP2, genFundRelKP3}},
	{id: "thermo.ent.third_law", label: "Teorema do calor de Nernst e a terceira lei", kps: [3]kpFunc{genThirdLawKP1, genThirdLawKP2, genThirdLawKP3}},
	{id: "thermo.ent.engine_cycles", label: "Ciclos termodinâmicos de Otto, Diesel e Brayton", kps: [3]kpFunc{genEngineCyclesKP1, genEngineCyclesKP2, genEngineCyclesKP3}},
	{id: "thermo.ent.entropy_maximum", label: "Princípios de máxima entropia e mínima energia", kps: [3]kpFunc{genEntropyMaxKP1, genEntropyMaxKP2, genEntropyMaxKP3}},

	// Subdomain 3: thermo.potentials
	{id: "thermo.pot.helmholtz", label: "Energia livre de Helmholtz e equilíbrio a T constante", kps: [3]kpFunc{genHelmholtzKP1, genHelmholtzKP2, genHelmholtzKP3}},
	{id: "thermo.pot.gibbs", label: "Energia livre de Gibbs e equilíbrio a T e P constantes", kps: [3]kpFunc{genGibbsKP1, genGibbsKP2, genGibbsKP3}},
	{id: "thermo.pot.maxwell_relations", label: "Relações termodinâmicas de Maxwell", kps: [3]kpFunc{genMaxwellKP1, genMaxwellKP2, genMaxwellKP3}},
	{id: "thermo.pot.thermodynamic_identities", label: "Funções de resposta e identidades termodinâmicas", kps: [3]kpFunc{genThermoIdentKP1, genThermoIdentKP2, genThermoIdentKP3}},
	{id: "thermo.pot.chemical_potential", label: "Potencial químico e equilíbrio difusivo", kps: [3]kpFunc{genChemPotKP1, genChemPotKP2, genChemPotKP3}},
	{id: "thermo.pot.gibbs_duhem", label: "Extensividade e a relação de Gibbs-Duhem", kps: [3]kpFunc{genGibbsDuhemKP1, genGibbsDuhemKP2, genGibbsDuhemKP3}},
	{id: "thermo.pot.phase_coexistence", label: "Coexistência de fases e regra das fases de Gibbs", kps: [3]kpFunc{genPhaseCoexKP1, genPhaseCoexKP2, genPhaseCoexKP3}},
	{id: "thermo.pot.clausius_clapeyron", label: "Inclinação de coexistência de Clausius-Clapeyron", kps: [3]kpFunc{genClausiusClapeyronKP1, genClausiusClapeyronKP2, genClausiusClapeyronKP3}},
	{id: "thermo.pot.critical_points", label: "Diagramas de fase, pontos críticos e construção de Maxwell", kps: [3]kpFunc{genCriticalPtsKP1, genCriticalPtsKP2, genCriticalPtsKP3}},
	{id: "thermo.pot.chemical_equilibrium", label: "Lei da ação das massas na termodinâmica química", kps: [3]kpFunc{genChemEqKP1, genChemEqKP2, genChemEqKP3}},

	// Subdomain 4: thermo.kinetic_ensembles
	{id: "thermo.kin.kinetic_pressure", label: "Teoria cinética da pressão e temperatura do gás ideal", kps: [3]kpFunc{genKinPressureKP1, genKinPressureKP2, genKinPressureKP3}},
	{id: "thermo.kin.maxwell_boltzmann", label: "Distribuição de velocidades de Maxwell-Boltzmann", kps: [3]kpFunc{genMBDistKP1, genMBDistKP2, genMBDistKP3}},
	{id: "thermo.kin.mean_free_path", label: "Seção de choque de colisão, caminho livre médio e transporte", kps: [3]kpFunc{genMFPKP1, genMFPKP2, genMFPKP3}},
	{id: "thermo.kin.microstates_boltzmann", label: "Microestados, multiplicidade e entropia de Boltzmann", kps: [3]kpFunc{genMicrostatesKP1, genMicrostatesKP2, genMicrostatesKP3}},
	{id: "thermo.kin.microcanonical", label: "Conjunto microcanônico e volume do espaço de fases", kps: [3]kpFunc{genMicrocanonicalKP1, genMicrocanonicalKP2, genMicrocanonicalKP3}},
	{id: "thermo.kin.canonical_boltzmann", label: "Conjunto canônico e pesos de Boltzmann", kps: [3]kpFunc{genCanonicalKP1, genCanonicalKP2, genCanonicalKP3}},
	{id: "thermo.kin.partition_function", label: "Função de partição canônica e energia livre", kps: [3]kpFunc{genPartitionKP1, genPartitionKP2, genPartitionKP3}},
	{id: "thermo.kin.energy_fluctuations", label: "Flutuações de energia e capacidade térmica em conjuntos canônicos", kps: [3]kpFunc{genEnergyFluctKP1, genEnergyFluctKP2, genEnergyFluctKP3}},
	{id: "thermo.kin.grand_canonical", label: "Conjunto grande canônico e grande potencial", kps: [3]kpFunc{genGrandCanKP1, genGrandCanKP2, genGrandCanKP3}},
	{id: "thermo.kin.sackur_tetrode", label: "Função de partição do gás ideal clássico e paradoxo de Gibbs", kps: [3]kpFunc{genSackurTetrodeKP1, genSackurTetrodeKP2, genSackurTetrodeKP3}},

	// Subdomain 5: thermo.quantum_stat
	{id: "thermo.qstat.equipartition", label: "Teorema da equipartição e sua falha quântica", kps: [3]kpFunc{genEquipartitionKP1, genEquipartitionKP2, genEquipartitionKP3}},
	{id: "thermo.qstat.density_of_states", label: "Densidade de estados quântica no espaço de momentos", kps: [3]kpFunc{genDOSKP1, genDOSKP2, genDOSKP3}},
	{id: "thermo.qstat.quantum_occupations", label: "Bósons e férmions indistinguíveis em conjuntos grande canônicos", kps: [3]kpFunc{genQuantumOccKP1, genQuantumOccKP2, genQuantumOccKP3}},
	{id: "thermo.qstat.fermi_dirac", label: "Estatística de Fermi-Dirac e energia de Fermi", kps: [3]kpFunc{genFermiDiracKP1, genFermiDiracKP2, genFermiDiracKP3}},
	{id: "thermo.qstat.degenerate_fermi_gas", label: "Gás de Fermi degenerado e expansão de Sommerfeld", kps: [3]kpFunc{genDegenFermiKP1, genDegenFermiKP2, genDegenFermiKP3}},
	{id: "thermo.qstat.bose_einstein", label: "Estatística de Bose-Einstein e limites do potencial químico", kps: [3]kpFunc{genBoseEinsteinKP1, genBoseEinsteinKP2, genBoseEinsteinKP3}},
	{id: "thermo.qstat.bec", label: "Condensação de Bose-Einstein", kps: [3]kpFunc{genBECKP1, genBECKP2, genBECKP3}},
	{id: "thermo.qstat.planck_blackbody", label: "Gás de fótons e radiação de corpo negro de Planck", kps: [3]kpFunc{genPlanckKP1, genPlanckKP2, genPlanckKP3}},
	{id: "thermo.qstat.debye_solids", label: "Fônons e o modelo de Debye para sólidos", kps: [3]kpFunc{genDebyeKP1, genDebyeKP2, genDebyeKP3}},
	{id: "thermo.qstat.ising_mean_field", label: "Modelo de Ising e transições de fase de campo médio", kps: [3]kpFunc{genIsingKP1, genIsingKP2, genIsingKP3}},
}

func Register(reg *generator.Registry) {
	for i := range waveConcepts {
		g := &waveConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *waveGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	return g.kps[kp-1](g.id, kp)
}

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func pickInt(vals []int) int {
	return vals[rand.Intn(len(vals))]
}

func pickFloat(vals []float64) float64 {
	return vals[rand.Intn(len(vals))]
}

func round2(x float64) float64 {
	r := math.Round(x*100) / 100
	if math.Abs(r) < 0.005 {
		return 0
	}
	return r
}

func fmtFloat2(x float64) string {
	return fmt.Sprintf("%.2f", round2(x))
}

func fmtClean(x float64) string {
	if math.Abs(x-math.Round(x)) < 1e-9 {
		v := int64(math.Round(x))
		if v == 0 {
			return "0"
		}
		return strconv.FormatInt(v, 10)
	}
	return strconv.FormatFloat(x, 'f', -1, 64)
}

func chooseInt(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 0; i < k; i++ {
		out = out * (n - i) / (i + 1)
	}
	return out
}

func mkProblem(conceptID, kind string, kp int, question, answer, explanation string, meta physMeta, params map[string]string) generator.Problem {
	facts := map[string]string{
		"concept":         conceptID,
		"kp":              strconv.Itoa(kp),
		"kind":            kind,
		"answer":          answer,
		"unit":            meta.unit,
		"dimension":       meta.dimension,
		"sign_convention": meta.signConvention,
		"coordinates":     meta.coordinates,
		"model_validity":  meta.modelValidity,
		"limiting_case":   meta.limitingCase,
	}
	for k, v := range params {
		facts[k] = v
	}
	return generator.Problem{
		Question:    question,
		Answer:      answer,
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
	}
}
