'use client'

import dynamic from 'next/dynamic'
import Image from 'next/image'
import {
  bodyStyle,
  codeBlockStyle,
  h2Style,
  inlineCodeStyle,
  monoFont,
  mutedCodeStyle,
  roman,
  stepLiStyle,
  tableCellStyle,
  tableHeaderStyle,
} from './styles'
import { CONCEPT_COUNT, DOMAIN_COUNT } from '../../lib/curriculumFacts'

const StudentModelFlow = dynamic(() => import('../../components/StudentModelFlow'), {
  ssr: false,
  loading: () => <div style={{ height: 320, border: '0.5px solid var(--border)', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--text-muted)', fontFamily: monoFont, fontSize: '13px' }}>Carregando&hellip;</div>,
})

const DiagnosticFlow = dynamic(() => import('../../components/DiagnosticFlow'), {
  ssr: false,
  loading: () => <div style={{ height: 420, border: '0.5px solid var(--border)', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--text-muted)', fontFamily: monoFont, fontSize: '13px' }}>Carregando&hellip;</div>,
})

const SchedulerFlow = dynamic(() => import('../../components/SchedulerFlow'), {
  ssr: false,
  loading: () => <div style={{ height: 320, border: '0.5px solid var(--border)', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--text-muted)', fontFamily: monoFont, fontSize: '13px' }}>Carregando&hellip;</div>,
})

const GradingFlow = dynamic(() => import('../../components/GradingFlow'), {
  ssr: false,
  loading: () => <div style={{ height: 300, border: '0.5px solid var(--border)', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--text-muted)', fontFamily: monoFont, fontSize: '13px' }}>Carregando&hellip;</div>,
})

export function ConceptGraphSection() {
  return (
    <section id="concept-graph" className="mt-12 pt-6 scroll-mt-28">
      <h2 style={h2Style}>O grafo de conceitos</h2>
      <p style={bodyStyle}>
        O Mathua Brasil representa o conhecimento matemático como um grafo acíclico direcionado
        (DAG). Cada nó do grafo é um conceito atômico: a menor unidade de conhecimento matemático
        que pode ser praticada e dominada de forma independente. Cada aresta direcionada indica
        uma relação de pré-requisito. Se o conceito B recebe uma aresta do conceito A, então A
        precisa ser dominado antes que B seja apresentado ao estudante.
      </p>
      <p style={bodyStyle}>
        Nesta edição em português, o grafo ativo reúne os conteúdos de Ensino Fundamental, Ensino
        Médio e preparação para o ENEM (no currículo completo do projeto base há{' '}
        {CONCEPT_COUNT} conceitos distribuídos em {DOMAIN_COUNT} domínios).
      </p>
      <pre style={codeBlockStyle}>
{`{
  "id": "frac.add.diff",
  "label": "Somar frações com denominadores diferentes",
  "domain": "fractions",
  "subdomain": "fractions.addition",
  "prerequisites": ["frac.add.same", "arith.factor.lcm"],
  "mastery_threshold": { "streak": 5, "avg_time_seconds": 18.0 }
}`}
      </pre>
      <p style={bodyStyle}>
        O grafo é armazenado em um arquivo JSON simples:{' '}
        <code style={inlineCodeStyle}>data/concepts.json</code>, e pode ser editado pela
        comunidade. Um validador do grafo é executado a cada pull request e rejeita qualquer
        alteração que introduza um ciclo.
      </p>
      <div className="flex items-center gap-2 flex-wrap my-6">
        <span style={{ fontFamily: monoFont, fontSize: '13px', color: 'var(--accent-blue)' }}>arith.factor.gcf</span>
        <span style={{ color: 'var(--border-strong)', fontFamily: monoFont }}>→</span>
        <span style={{ fontFamily: monoFont, fontSize: '13px', color: 'var(--accent-blue)' }}>arith.factor.lcm</span>
        <span style={{ color: 'var(--border-strong)', fontFamily: monoFont }}>→</span>
        <span style={{ fontFamily: monoFont, fontSize: '13px', color: 'var(--accent-blue)' }}>frac.add.diff</span>
        <span style={{ color: 'var(--border-strong)', fontFamily: monoFont }}>→</span>
        <span style={{ fontFamily: monoFont, fontSize: '13px', color: 'var(--accent-blue)' }}>frac.mixed.add</span>
      </div>
    </section>
  )
}

export function StudentModelSection() {
  const rows: [string, string, string][] = [
    ['Adição com um dígito', '5', '8 segundos'],
    ['Tabuada de multiplicação', '7', '6 segundos'],
    ['Somar frações com denominadores diferentes', '5', '18 segundos'],
    ['Resolver equações de adição de um passo', '5', '12 segundos'],
    ['Divisão longa', '5', '20 segundos'],
  ]
  return (
    <section id="student-model" className="mt-12 pt-6 scroll-mt-28">
      <h2 style={h2Style}>O modelo do estudante</h2>
      <p style={bodyStyle}>
        Cada conceito do grafo possui um estado próprio para cada estudante:
      </p>

      <StudentModelFlow />

      {/* Mobile: stacked labeled cards */}
      <div className="sm:hidden space-y-2 w-full max-w-[720px] mx-auto min-w-0 my-6">
        {rows.map(([concept, streak, time]) => (
          <div key={`card-${concept}`} className="border-[0.5px] border-mathua-border p-3 min-w-0 overflow-hidden text-center">
            <div className="font-mono text-[12px] text-mathua-primary mb-1 break-words">{concept}</div>
            <div className="flex flex-wrap justify-center gap-x-4 gap-y-0.5 font-mono text-[11px] text-mathua-muted">
              <span>{streak} acertos seguidos</span>
              <span>{time}</span>
            </div>
          </div>
        ))}
      </div>

      {/* Desktop: real table */}
      <div className="hidden sm:block overflow-x-auto overscroll-x-contain w-[calc(100%+2rem)] -mx-4 px-4 sm:w-full sm:mx-0 sm:px-0 my-6">
        <table className="w-full"
          style={{
            width: '100%',
            borderCollapse: 'collapse',
            border: 'none',
            background: 'transparent',
          }}
        >
          <thead>
            <tr style={{ background: 'transparent' }}>
              <th style={tableHeaderStyle}>Habilidade</th>
              <th style={tableHeaderStyle}>Acertos seguidos necessários</th>
              <th style={tableHeaderStyle}>Tempo por questão</th>
            </tr>
          </thead>
          <tbody>
            {rows.map(([concept, streak, time]) => (
              <tr key={`row-${concept}`} style={{ background: 'transparent' }}>
                <td style={tableCellStyle}>{concept}</td>
                <td style={tableCellStyle}>{streak}</td>
                <td style={tableCellStyle}>{time}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  )
}

export function SpacedRepetitionSection() {
  return (
    <section id="spaced-repetition" className="mt-12 pt-6 scroll-mt-28">
      <h2 style={h2Style}>Repetição espaçada</h2>
      <p style={bodyStyle}>
        Quando um conceito atinge o estado MASTERED (dominado), o sistema agenda imediatamente
        a próxima revisão usando uma versão simplificada do algoritmo SM-2.
      </p>
      <pre style={codeBlockStyle}>
{`first review:   1 day
second review:  3 days
third review:  interval × ease_factor
ease_factor: começa em 2.5
diminui em 0.2 a cada revisão errada
valor mínimo: 1.3`}
      </pre>
      <p style={bodyStyle}>
        As revisões não ficam isoladas em um &quot;modo de revisão&quot; separado: elas são
        integradas em cada sessão pelo agendador, que mantém automaticamente o equilíbrio de
        70/30 entre conteúdo novo e revisão.
      </p>
    </section>
  )
}

export function DiagnosticSection() {
  const steps = [
    "O grafo de conceitos é ordenado topologicamente. O diagnóstico monta um conjunto de cobertura a partir das raízes do grafo e de conceitos espaçados de forma uniforme.",
    "Se o estudante acerta dentro do limite de tempo, o algoritmo avança e testa um conceito mais adiante na cadeia de pré-requisitos.",
    "Se o estudante erra ou ultrapassa o dobro do tempo esperado, o algoritmo recua e testa um conceito anterior na cadeia.",
    "A avaliação continua com múltiplas sondagens por conceito até estabelecer claramente o ponto de partida do estudante.",
    "O diagnóstico registra uma estimativa inicial de domínio para cada conceito percorrido. Conceitos acertados entram como LEARNING. Conceitos respondidos com rapidez e precisão contam como MASTERED condicionalmente e são pulados nas sessões iniciais.",
  ]
  return (
    <section id="diagnostic" className="mt-12 pt-6 scroll-mt-28">
      <h2 style={h2Style}>O algoritmo diagnóstico</h2>
      <p style={bodyStyle}>
        Ao iniciar pela primeira vez no Mathua Brasil, o estudante faz uma sessão de Teste
        Adaptativo Computadorizado (CAT). O objetivo é encontrar o ponto de partida ideal com o
        menor número possível de questões.
      </p>
      <ol className="list-none my-4">
        {steps.map((step, i) => (
          <li key={step} style={stepLiStyle}>
            <span
              style={{
                position: 'absolute',
                left: 0,
                fontFamily: monoFont,
                fontSize: '13px',
                color: 'var(--accent-blue)',
              }}
            >
              {roman(i + 1)}.
            </span>
            {step}
          </li>
        ))}
      </ol>
      <DiagnosticFlow />
      <p style={bodyStyle}>
        O teste diagnóstico faz o mínimo possível de perguntas. Sem esse algoritmo, uma avaliação
        simples de {CONCEPT_COUNT} conceitos poderia exigir até {CONCEPT_COUNT} questões. A
        abordagem CAT, escolhendo cada questão por ganho de informação sobre um conjunto de
        cobertura, reduz esse total em cerca de 94%.
      </p>
      <p style={bodyStyle}>
        O teste diagnóstico pode ser refeito a qualquer momento pelo seu perfil. Refazê-lo não
        apaga o progresso: ele cria uma nova estimativa de conhecimento que é combinada aos dados
        existentes, sempre privilegiando a estimativa mais otimista para que ninguém seja
        penalizado ao se reavaliar.
      </p>
      <style>{`ol { counter-reset: step-counter; }`}</style>
    </section>
  )
}

export function SchedulerSection() {
  const rules = [
    "Um conceito cujos pré-requisitos não estão todos no estado MASTERED nunca é exibido.",
    "O mesmo conceito nunca aparece duas vezes seguidas.",
    "O agendador busca uma composição de sessão com 70% de conteúdo novo ou em prática e 30% de revisão.",
  ]
  return (
    <section id="scheduler" className="mt-12 pt-6 scroll-mt-28">
      <h2 style={h2Style}>O algoritmo de seleção de tarefas</h2>
      <p style={bodyStyle}>
        O agendador é executado após o envio de cada resposta. Ele escolhe o próximo conceito
        calculando uma pontuação de prioridade para cada conceito elegível.
      </p>
      <pre style={codeBlockStyle}>
{`priority = (0.7 × days_since_last_seen)
+ (0.3 × (1.0 − mastery_score))
+ 5.0   if status == DECAYING
+ 2.0   if newly unlocked this session`}
      </pre>
      <p style={bodyStyle}>
        Três regras rígidas aplicadas pelo agendador independentemente da prioridade:
      </p>
      {rules.map((rule) => (
        <div
          key={rule}
          style={{
            fontFamily: bodyFontFallback,
            fontSize: '0.95rem',
            color: 'var(--text-secondary)',
            lineHeight: 1.7,
            borderLeft: '2px solid var(--accent-blue)',
            paddingLeft: '1rem',
            margin: '0.5rem 0',
          }}
        >
          {rule}
        </div>
      ))}
      <SchedulerFlow />
    </section>
  )
}

const bodyFontFallback = "var(--font-space-grotesk), 'Space Grotesk', serif"

export function ScoringSection() {
  return (
    <section id="scoring" className="mt-12 pt-6 scroll-mt-28">
      <h2 style={h2Style}>Pontuação e ranking</h2>
      <p style={bodyStyle}>
        O Mathua Brasil acompanha dois sistemas de pontuação independentes:
      </p>
      <pre style={codeBlockStyle}>
{`topic_score = (mastered_concepts × 100)
+ Σ speed_bonus per mastered concept
+ domain_completion_bonus (200 pts if all concepts mastered)
speed_bonus = max(0, (time_limit − avg_time) / time_limit × 50)`}
      </pre>
      <pre style={codeBlockStyle}>
{`weekly_score = (concepts_mastered_this_week × 100)
+ speed_bonus_this_week
+ (current_day_streak × 10)`}
      </pre>
    </section>
  )
}

export function GeneratorsSection() {
  return (
    <section id="generators" className="mt-12 pt-6 scroll-mt-28">
      <h2 style={h2Style}>Problemas baseados em geradores</h2>
      <p style={bodyStyle}>
        Cada questão é criada sob demanda por uma função Go parametrizada: um gerador. Não há
        um banco estático de questões.
      </p>
      <pre style={{ ...codeBlockStyle, whiteSpace: 'pre', overflowX: 'auto' }}>
{`// internal/generator/arithmetic/add.go
type AddSingleGen struct{}

func (g *AddSingleGen) Generate(difficulty float64) generator.Problem {
    max := int(5 + difficulty*4)
    a   := rand.Intn(max) + 2
    b   := rand.Intn(max) + 2
    ans := a + b
    return generator.Problem{
        Question:    fmt.Sprintf("%d + %d = ?", a, b),
        Answer:      strconv.Itoa(ans),
        Explanation: fmt.Sprintf("%d + %d = %d", a, b, ans),
    }
}`}
      </pre>
      <p style={bodyStyle}>
        O parâmetro <code style={inlineCodeStyle}>difficulty</code> ajusta o tamanho dos
        operandos de 0,0 a 1,0. O agendador informa esse valor com base na pontuação atual de
        domínio do estudante.
      </p>
    </section>
  )
}

export function SymbolicGradingSection() {
  return (
    <section id="symbolic-grading" className="mt-12 pt-6 scroll-mt-28">
      <h2 style={h2Style}>Correção de expressões com SymPy</h2>
      <p style={bodyStyle}>
        A partir da álgebra, as respostas passam a ser expressões:{' '}
        <code style={mutedCodeStyle}>x = 4</code>,{' '}
        <code style={mutedCodeStyle}>(x+2)(x+3)</code>,{' '}
        <code style={mutedCodeStyle}>2x&#178; + 3x - 5</code>, em que uma comparação numérica
        simples não basta. O sistema usa correção híbrida em Go e Python: o roteador despacha
        nove tipos de correção (seis em Go puro), e a equivalência matemática para álgebra,
        trigonometria e outros tópicos simbólicos é verificada por um subprocesso Python com{' '}
        <code style={inlineCodeStyle}>sympy</code> empacotado na imagem de produção.
      </p>
      <p style={bodyStyle}>
        O <code style={inlineCodeStyle}>Router</code> seleciona o corretor por{' '}
        <code style={mutedCodeStyle}>grading_type</code>. Conceitos do tipo{' '}
        <code style={mutedCodeStyle}>symbolic</code>,{' '}
        <code style={mutedCodeStyle}>polynomial</code> ou{' '}
        <code style={mutedCodeStyle}>expression</code> vão para{' '}
        <code style={inlineCodeStyle}>gradeSymPy</code>, que mantém um subprocesso Python 3
        ativo. A imagem de produção instala a versão fixada do SymPy e interrompe o build se
        ele não conseguir corrigir expressões, evitando caminhos de contingência silenciosos.
      </p>
      <GradingFlow />
      <pre style={{ ...codeBlockStyle, whiteSpace: 'pre', overflowX: 'auto' }}>
{`// internal/grader/router.go
func (r *Router) Grade(t GradingType, expected, answer string) Result {
    switch t {
    case GradingNumeric:
        return r.numeric.grade(expected, answer)
    case GradingPolynomial, GradingExpression, GradingSymbolic:
        return gradeSymPy(expected, answer) // Python subprocess
    case GradingMultipleChoice:
        return r.choice.grade(expected, answer)
    case GradingComparison:
        return r.comparison.grade(expected, answer)
    case GradingOrdering:
        return r.ordering.grade(expected, answer)
    case GradingTuple:
        return r.tuple.grade(expected, answer)
    case GradingComplex:
        return r.complex.grade(expected, answer)
    }
}

// internal/engine/engine.go, um gerador pode sobrescrever o roteador:
func (e *Engine) gradeAnswer(conceptID, expected, answer string) grader.Result {
    if gen, err := e.registry.Get(conceptID); err == nil {
        if gg, ok := gen.(generator.GradedGenerator); ok {
            return gg.Grade(expected, answer)
        }
    }
    return e.gr.Grade(gradingTypeOf(conceptID), expected, answer)
}`}
      </pre>
      <p style={bodyStyle}>
        O cliente Go envia requisições JSON ao subprocesso Python via stdin. O SymPy analisa as
        duas expressões em árvores sintáticas e verifica a equivalência com{' '}
        <code style={inlineCodeStyle}>simplify(expected - answer) == 0</code>. Isso reconhece
        identidades que comparações de texto ou de coeficientes jamais detectariam:
      </p>
      <pre style={codeBlockStyle}>
{`# grading/sympy_service.py
import sys, json
from sympy import simplify, parse_expr, Symbol

for line in sys.stdin:
    req = json.loads(line)
    expected = parse_expr(req["expected"])
    answer   = parse_expr(req["answer"])
    correct  = simplify(expected - answer) == 0
    print(json.dumps({"id": req["id"], "correct": correct}))`}
      </pre>
      <p style={bodyStyle}>
        Exemplos de equivalências que o SymPy detecta:
        <span style={{ display: 'block', fontFamily: monoFont, fontSize: '13px', marginTop: '0.5rem', color: 'var(--text-muted)' }}>
          x² + 2x + 1 == (x+1)²{' · '}
          sin²(x) + cos²(x) == 1{' · '}
          xe^x − e^x + C == e^x(x−1) + C{' · '}
          2e^(2x) == 2exp(2x)
        </span>
      </p>
    </section>
  )
}

export function MeasuringLearningSection() {
  const rows: [string, string][] = [
    ['Taxa de acerto na 1ª tentativa', 'Proporção de conceitos acertados logo na primeira tentativa.'],
    ['Taxa de acerto na 2ª tentativa', 'Proporção acertada nas duas primeiras tentativas — a métrica de recuperação. Uma distância grande entre a 1ª e a 2ª indica que o conteúdo é compreendido com feedback, mas ainda não está automático.'],
    ['Média de tentativas por conceito', 'Média de tentativas por conceito; tende a cair conforme a fluência aumenta.'],
    ['Retenção', 'Estudantes ativos em duas ou mais semanas distintas ÷ total de estudantes que já tentaram alguma questão. É um sinal agregado de coorte, não uma curva semanal.'],
    ['Tendência da 1ª tentativa', 'Última semana menos primeira semana. Valores positivos indicam melhora de precisão no período observado, mas são ruidosos com poucos dados.'],
  ]
  return (
    <section id="measuring-learning" className="mt-12 pt-6 scroll-mt-28">
      <h2 style={h2Style}>Medindo a aprendizagem</h2>
      <p style={bodyStyle}>
        Cada resposta grava uma linha no registro de tentativas: estudante, conceito, acerto ou
        erro, tempo decorrido e carimbo de data/hora. Nada é amostrado ou agregado na gravação;
        todas as métricas abaixo são calculadas a partir desse log bruto, por estudante ou para
        toda a plataforma.
      </p>

      {/* Mobile: stacked labeled cards */}
      <div className="sm:hidden space-y-2 w-full max-w-[720px] mx-auto min-w-0 my-6">
        {rows.map(([metric, meaning]) => (
          <div key={`card-${metric}`} className="border-[0.5px] border-mathua-border p-3 min-w-0 overflow-hidden">
            <div className="font-mono text-[12px] text-mathua-primary mb-1 break-words">{metric}</div>
            <div className="font-mono text-[11px] text-mathua-muted">{meaning}</div>
          </div>
        ))}
      </div>

      {/* Desktop: real table */}
      <div className="hidden sm:block overflow-x-auto overscroll-x-contain w-[calc(100%+2rem)] -mx-4 px-4 sm:w-full sm:mx-0 sm:px-0 my-6">
        <table className="w-full"
          style={{
            width: '100%',
            borderCollapse: 'collapse',
            border: 'none',
            background: 'transparent',
          }}
        >
          <thead>
            <tr style={{ background: 'transparent' }}>
              <th style={tableHeaderStyle}>Métrica</th>
              <th style={tableHeaderStyle}>O que significa</th>
            </tr>
          </thead>
          <tbody>
            {rows.map(([metric, meaning]) => (
              <tr key={`row-${metric}`} style={{ background: 'transparent' }}>
                <td style={tableCellStyle}>{metric}</td>
                <td style={tableCellStyle}>{meaning}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div style={{
        border: '0.5px solid var(--border)',
        padding: '1rem',
        background: 'var(--surface)',
      }}>
        <Image
          src="/figures/efficacy-overview.svg"
          alt="Taxas de acerto na primeira e na segunda tentativa entre os estudantes, com marcadores de referência do Math Academy"
          width={1198}
          height={778}
          style={{ maxWidth: '100%', height: 'auto', display: 'block' }}
        />
      </div>
      <p style={bodyStyle}>
        Essas são métricas de uso, não uma alegação de eficácia causal: não há grupo de controle
        nem randomização. Compare a evolução do mesmo estudante ao longo das semanas, e não
        estudantes em fronteiras diferentes, e leia sempre a taxa semanal junto com o número de
        estudantes ativos — uma semana com três tentativas pode mostrar 0% ou 100% por acaso.
      </p>
      <p style={{ fontFamily: monoFont, fontSize: '12px', color: 'var(--text-muted)', lineHeight: 1.7 }}>
        A figura acima é atualizada semanalmente a partir do registro global da instância; leia-a
        junto com o tamanho da amostra na legenda. Números iniciais oscilam bastante — isso é
        normal, não um veredito. Seus indicadores individuais ficam no seu{' '}
        <a href="/profile#efficacy" className="link-underline" style={{ color: 'var(--accent-blue)' }}>Perfil</a>,
        e a metodologia completa com os comandos de geração está na{' '}
        <a href="/docs/efficacy" className="link-underline" style={{ color: 'var(--accent-blue)' }}>Documentação</a>.
      </p>
    </section>
  )
}
