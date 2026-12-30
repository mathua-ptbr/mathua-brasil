# Eliminação de quantificadores

Quantificadores aninhados tornam as fórmulas de primeira ordem difíceis de avaliar e de classificar geometricamente. Uma teoria $T$ admite **eliminação de quantificadores (EQ)** quando toda fórmula $\varphi(\bar{x})$ é equivalente, módulo $T$, a uma fórmula sem quantificadores $\psi(\bar{x})$ com as mesmas variáveis livres. Quando a EQ vale — como nas ordens lineares densas sem extremos (DLO), nos corpos algebricamente fechados (ACF) e nos corpos reais fechados (RCF) —, todo conjunto definível se reduz a uma combinação booleana finita de condições atômicas, o que torna a completude, a modelocompletude e a decidibilidade muito mais fáceis de estabelecer.

## Equivalência sem quantificadores e redução a um único quantificador

Uma teoria $T$ tem **eliminação de quantificadores** se, para toda $\mathcal{L}$-fórmula $\varphi(\bar{x})$, existe uma $\mathcal{L}$-fórmula sem quantificadores $\psi(\bar{x})$ tal que $T \models \forall \bar{x}\,(\varphi(\bar{x}) \leftrightarrow \psi(\bar{x}))$. Para provar a EQ, não é necessário eliminar blocos arbitrários de quantificadores de uma só vez: basta eliminar um único quantificador existencial aplicado a uma conjunção de literais (fórmulas atômicas e atômicas negadas), $\exists y\,\bigwedge_{i=1}^m \ell_i(\bar{x}, y)$. Aplicar esse passo de dentro para fora remove todos os quantificadores indutivamente, pois $\forall y\,\theta \equiv \neg\exists y\,\neg\theta$ e toda fórmula sem quantificadores se converte à forma normal disjuntiva.

## Exemplos clássicos de EQ: DLO, ACF e RCF

Em **DLO** ($\mathcal{L} = \{<\}$), uma conjunção de literais de ordem em $y$ impõe cotas inferiores $x_i < y$, cotas superiores $y < x_j$, igualdades $y = x_k$ e desigualdades $y \neq x_r$. Como a ordem é densa e sem extremos, $\exists y\,(\bigwedge_i x_i < y \land \bigwedge_j y < x_j)$ vale se, e somente se, toda cota inferior estiver estritamente abaixo de toda cota superior: $\bigwedge_{i, j} (x_i < x_j)$. Em **$\mathrm{ACF}_p$** ($\mathcal{L} = \{0, 1, +, -, \cdot\}$), o teorema de Chevalley mostra que projeções de conjuntos construtíveis são construtíveis, o que fornece a EQ. Em **RCF** ($\mathcal{L} = \{0, 1, +, -, \cdot, <\}$), a eliminação de Tarski-Seidenberg reduz $\exists y$ sobre desigualdades polinomiais a condições semialgébricas sem quantificadores, como $\exists y\,(a y^2 + b y + c = 0) \iff (a \neq 0 \land b^2 - 4ac \ge 0) \lor (a = 0 \land (b \neq 0 \lor c = 0))$.

## Consequências: modelocompletude, teste de subestrutura e completude

Sempre que $T$ tem eliminação de quantificadores, todo mergulho $j \colon \mathcal{M} \hookrightarrow \mathcal{N}$ entre modelos de $T$ é automaticamente um **mergulho elementar** ($T$ é **modelocompleta**), pois a verdade sem quantificadores é preservada por todos os mergulhos. Se, além disso, $T$ tem uma subestrutura prima que se mergulha em todo modelo de $T$ (por exemplo, $\mathbb{F}_p$ em $\mathrm{ACF}_p$, ou a subestrutura vazia em DLO), então $T$ é **completa**: toda sentença se reduz a uma sentença sem quantificadores cuja verdade é fixada por essa subestrutura comum.

## Definição

Seja $T$ uma $\mathcal{L}$-teoria.
1. $T$ **admite eliminação de quantificadores (EQ)** se, e somente se, para toda $\mathcal{L}$-fórmula $\varphi(x_1, \dots, x_n)$ (incluindo $n = 0$ se $\mathcal{L}$ tem constantes, ou permitindo $\top, \bot$), existe uma $\mathcal{L}$-fórmula sem quantificadores $\psi(x_1, \dots, x_n)$ tal que $T \models \forall x_1 \dots \forall x_n\,(\varphi(\bar{x}) \leftrightarrow \psi(\bar{x}))$.
2. Uma fórmula $\theta$ é **existencial primitiva** se tem a forma $\exists y\,\bigwedge_{i=1}^m \ell_i(\bar{x}, y)$, em que cada $\ell_i$ é uma fórmula atômica ou atômica negada.

## Teorema

**Critério de redução existencial primitiva para a EQ.** Uma $\mathcal{L}$-teoria $T$ admite eliminação de quantificadores se, e somente se, toda fórmula existencial primitiva $\exists y\,\bigwedge_{i=1}^m \ell_i(\bar{x}, y)$ é equivalente, módulo $T$, a uma fórmula sem quantificadores $\psi(\bar{x})$.

## Demonstração

A necessidade é imediata, pois fórmulas existenciais primitivas são $\mathcal{L}$-fórmulas. Para a suficiência, prove por indução estrutural sobre $\varphi$ que toda $\mathcal{L}$-fórmula é $T$-equivalente a uma fórmula sem quantificadores. As fórmulas atômicas já são sem quantificadores, e combinações booleanas de fórmulas sem quantificadores permanecem sem quantificadores. Como $\forall y\,\theta \equiv \neg\exists y\,\neg\theta$, basta tratar $\varphi = \exists y\,\theta(\bar{x}, y)$. Pela hipótese de indução, $\theta(\bar{x}, y)$ é $T$-equivalente a uma fórmula sem quantificadores $\theta'(\bar{x}, y)$. Coloque $\theta'(\bar{x}, y)$ na forma normal disjuntiva $\bigvee_{r=1}^k C_r(\bar{x}, y)$, em que cada $C_r$ é uma conjunção de literais. Como $\exists y$ distribui sobre disjunções finitas,
$$T \models \exists y\,\theta(\bar{x}, y) \leftrightarrow \bigvee_{r=1}^k \exists y\,C_r(\bar{x}, y).$$
Pela hipótese, cada disjunto $\exists y\,C_r(\bar{x}, y)$ é $T$-equivalente a uma fórmula sem quantificadores $\psi_r(\bar{x})$, logo $\bigvee_{r=1}^k \psi_r(\bar{x})$ é sem quantificadores e $T$-equivalente a $\varphi$.

## Exemplo resolvido

Elimine o quantificador de $\varphi(x_1, x_2, x_3, y_1, y_2) \equiv \exists z\,\bigl(x_1 < z \land x_2 < z \land x_3 < z \land z < y_1 \land z < y_2\bigr)$ em DLO. Existe uma testemunha $z$ estritamente entre o máximo de $\{x_1, x_2, x_3\}$ e o mínimo de $\{y_1, y_2\}$ se, e somente se, toda cota inferior for estritamente menor que toda cota superior:
$$\psi \equiv \bigwedge_{i=1}^3 \bigwedge_{j=1}^2 (x_i < y_j).$$
Essa conjunção sem quantificadores tem $3 \cdot 2 = 6$ desigualdades de ordem atômicas. Em geral, eliminar $\exists z$ com $p$ cotas inferiores estritas e $q$ cotas superiores estritas produz $p \cdot q$ comparações atômicas.

## Contraexemplo

A eliminação de quantificadores depende sensivelmente da assinatura escolhida $\mathcal{L}$. A teoria do corpo ordenado dos números reais $\mathrm{Th}(\mathbb{R}, 0, 1, +, -, \cdot)$ **sem** o símbolo de ordem $<$ *não* admite eliminação de quantificadores: a fórmula $\varphi(x) \equiv \exists y\,(y \neq 0 \land x = y \cdot y)$ define a semirreta positiva $(0, \infty)$. Toda fórmula sem quantificadores em $\{0, 1, +, -, \cdot\}$ em uma variável $x$ define uma combinação booleana finita de conjuntos de zeros de polinômios — portanto, ou um conjunto finito, ou um conjunto cofinito de $\mathbb{R}$. Como $(0, \infty)$ não é finito nem cofinito, $\varphi(x)$ não tem equivalente sem quantificadores enquanto $<$ não for acrescentado à assinatura.

### Erro comum

Os estudantes costumam acreditar que, se uma teoria falha na eliminação de quantificadores em uma assinatura $\mathcal{L}$, então sua teoria deve ser incompleta ou indecidível. A falha da EQ significa apenas que a assinatura carece de predicados básicos para alguns conjuntos definíveis: a aritmética de Presburger $(\mathbb{Z}, 0, 1, +, <)$ não tem EQ como escrita, mas passa a ter EQ (e a ser decidível) quando os predicados de divisibilidade $D_m(x) \equiv \exists y\,(m y = x)$ são acrescentados para todo $m \ge 2$.

## Conceitos relacionados

Esta aula se baseia em Validade e consequência semântica e em Equivalência elementar. Ela fornece a base para Conjuntos definíveis, Estruturas o-minimais e Tipos e espaços de tipos.
