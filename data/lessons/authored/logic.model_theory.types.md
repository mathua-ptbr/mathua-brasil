# Tipos e espaços de tipos

Um elemento $a$ dentro de um modelo $\mathcal{M}$ é conhecido pela lógica de primeira ordem apenas através das fórmulas que ele satisfaz sobre um conjunto de parâmetros $A \subseteq M$. Reunir todas essas fórmulas produz o **tipo completo** $\mathrm{tp}^{\mathcal{M}}(a/A)$, que funciona como um molde de primeira ordem para um elemento — exista ou não esse elemento atualmente dentro de $\mathcal{M}$. Organizar todos os $n$-tipos completos sobre $A$ em um espaço topológico $S_n^{\mathcal{M}}(A)$ transforma a compacidade modelo-teórica na compacidade do espaço de Stone e sustenta a saturação, a omissão de tipos e a teoria da estabilidade.

## Tipos parciais, $n$-tipos completos e realização

Seja $\mathcal{M}$ uma $\mathcal{L}$-estrutura e $A \subseteq M$ um conjunto de parâmetros. Seja $\mathcal{L}_A$ a expansão de $\mathcal{L}$ por constantes para $A$, e seja $\mathrm{Th}_A(\mathcal{M})$ a $\mathcal{L}_A$-teoria completa de $\mathcal{M}$. Um **$n$-tipo parcial** sobre $A$ é um conjunto $p(x_1, \dots, x_n)$ de $\mathcal{L}_A$-fórmulas finitamente satisfatível em $\mathcal{M}$. Um **$n$-tipo completo** sobre $A$ é um $n$-tipo maximal consistente: para toda $\mathcal{L}_A$-fórmula $\varphi(\bar{x})$, ou $\varphi \in p$ ou $\neg\varphi \in p$. Uma tupla $\bar{b} \in M^n$ **realiza** $p$ em $\mathcal{M}$ se $\mathcal{M} \models \varphi(\bar{b})$ para todo $\varphi \in p$; caso contrário, $\mathcal{M}$ **omite** $p$.

## Tipos isolados e a topologia de Stone em $S_n(A)$

O conjunto $S_n^{\mathcal{M}}(A)$ de todos os $n$-tipos completos sobre $A$ carrega a **topologia de Stone**, cujos conjuntos básicos abertos e fechados são $[\varphi] = \{p \in S_n^{\mathcal{M}}(A) : \varphi \in p\}$ quando $\varphi(\bar{x})$ percorre as $\mathcal{L}_A$-fórmulas. Como $\mathrm{Form}_n(\mathcal{L}_A)$ módulo equivalência em $\mathrm{Th}_A(\mathcal{M})$ forma uma álgebra de Boole, $S_n^{\mathcal{M}}(A)$ é um espaço compacto, de Hausdorff e totalmente desconexo. Um tipo $p \in S_n^{\mathcal{M}}(A)$ é **isolado** (principal) se $\{p\} = [\theta]$ para uma única fórmula consistente $\theta(\bar{x})$ (ou seja, $\mathrm{Th}_A(\mathcal{M}) \models \forall\bar{x}\,(\theta(\bar{x}) \to \varphi(\bar{x}))$ para toda $\varphi \in p$). Todo tipo isolado é automaticamente realizado em *todo* modelo de $\mathrm{Th}_A(\mathcal{M})$.

## Contagem de tipos sobre conjuntos finitos de parâmetros e estabilidade

Sobre um conjunto finito de parâmetros $A \subseteq M$ de tamanho $m$, a cardinalidade de $S_1^{\mathcal{M}}(A)$ mede quão intricadamente a teoria fatia o universo usando parâmetros. Em DLO, $m$ parâmetros ordenados $a_1 < \dots < a_m$ criam exatamente $m$ tipos de pontos realizados ($x = a_i$) e $m + 1$ tipos de intervalos (cortes) não realizados ($x < a_1$, $a_i < x < a_{i+1}$ e $a_m < x$), dando $|S_1^{\mathrm{DLO}}(A)| = 2m + 1$ tipos no total! Em $\mathrm{ACF}_0$, sobre $A = \mathbb{Q}$, há $\aleph_0$ 1-tipos algébricos (um por polinômio irredutível sobre $\mathbb{Q}$) e exatamente 1 tipo transcendente genérico.

## Definição

Seja $T$ uma $\mathcal{L}$-teoria completa, $\mathcal{M} \models T$ e $A \subseteq M$.
1. Um conjunto $p(\bar{x})$ de $\mathcal{L}_A$-fórmulas nas variáveis livres $\bar{x} = (x_1, \dots, x_n)$ é um **$n$-tipo completo sobre $A$** se, e somente se, $p(\bar{x}) \cup \mathrm{Th}_A(\mathcal{M})$ é finitamente satisfatível e, para toda $\mathcal{L}_A$-fórmula $\varphi(\bar{x})$, ou $\varphi \in p$ ou $\neg\varphi \in p$.
2. $S_n^{\mathcal{M}}(A)$ denota o conjunto de todos os $n$-tipos completos sobre $A$, munido da topologia gerada pela base de conjuntos abertos e fechados $\{[\varphi] : \varphi(\bar{x}) \in \mathrm{Form}_n(\mathcal{L}_A)\}$.
3. Um tipo $p \in S_n^{\mathcal{M}}(A)$ é **isolado** se, e somente se, $\{p\}$ é aberto em $S_n^{\mathcal{M}}(A)$, isto é, $\{p\} = [\theta]$ para alguma fórmula $\theta(\bar{x})$.

## Teorema

**Compacidade de $S_n^{\mathcal{M}}(A)$ e Realização em Extensões Elementares.**
1. O espaço de Stone $S_n^{\mathcal{M}}(A)$ é compacto, de Hausdorff e totalmente desconexo.
2. Todo $n$-tipo parcial $p(\bar{x})$ sobre $A$ é realizado em alguma extensão elementar $\mathcal{N} \succeq \mathcal{M}$.

## Demonstração

Para a propriedade de Hausdorff de $S_n^{\mathcal{M}}(A)$, se $p \neq q$, escolha $\varphi \in p \setminus q$; então $p \in [\varphi]$, $q \in [\neg\varphi]$ e $[\varphi] \cap [\neg\varphi] = \emptyset$, e como $[\varphi]^c = [\neg\varphi]$, todo conjunto básico aberto é aberto e fechado (logo, totalmente desconexo). Para a compacidade, suponha que uma família de conjuntos fechados $\{C_i : i \in I\}$ tenha a propriedade da interseção finita. Cada conjunto fechado é uma interseção de conjuntos básicos fechados $[\varphi]$, então substitua $\{C_i\}$ por uma família $\{[\varphi_j] : j \in J\}$ com a propriedade da interseção finita. Então, para qualquer $J_0 \subseteq J$ finito, existe $p \in \bigcap_{j \in J_0} [\varphi_j]$, logo $\mathrm{Th}_A(\mathcal{M}) \cup \{\varphi_j(\bar{c}) : j \in J_0\}$ é satisfatível (para constantes novas $\bar{c}$). Pelo Teorema da Compacidade de Primeira Ordem, $\mathrm{ElDiag}(\mathcal{M}) \cup \{\varphi_j(\bar{c}) : j \in J\}$ tem um modelo $\mathcal{N} \succeq \mathcal{M}$ com tupla $\bar{c}^{\mathcal{N}} \in N^n$. O tipo completo $q = \mathrm{tp}^{\mathcal{N}}(\bar{c}^{\mathcal{N}}/A)$ então pertence a $\bigcap_{j \in J} [\varphi_j]$, provando a compacidade. Aplicar exatamente o mesmo passo de compacidade a $\mathrm{ElDiag}(\mathcal{M}) \cup p(\bar{c})$ prova (2).

## Exemplo resolvido

Conte os 1-tipos completos sobre um subconjunto finito $A = \{a_1 < \dots < a_m\}$ de $(\mathbb{Q}, <)$ e também calcule o número de 2-tipos completos sobre $A$ com coordenadas distintas. Pela eliminação de quantificadores para DLO, um 1-tipo sobre $A$ é determinado de forma única por como $x$ se compara com $a_1, \dots, a_m$: ou $x = a_i$ ($m$ tipos de pontos isolados) ou $x$ cai em um dos $m + 1$ intervalos abertos ($m + 1$ tipos de intervalos isolados, pois cada intervalo é definido por $a_i < x < a_{i+1}$), dando $|S_1(A)| = 2m + 1$ (para $m = 5$, 11 tipos). Sobre um conjunto infinito $A = \mathbb{Q}$ em $\mathbb{R}$, por outro lado, cortes de Dedekind irracionais como $\{x > q : q < \sqrt{2}\} \cup \{x < q : q > \sqrt{2}\}$ são 1-tipos **não isolados** omitidos por $(\mathbb{Q}, <)$ e realizados em $(\mathbb{R}, <)$.

## Contraexemplo

Um tipo completo não isolado *não* precisa ser realizado em um dado modelo, ainda que seja consistente com $\mathrm{Th}_A(\mathcal{M})$. Em $\mathcal{M} = (\mathbb{N}, 0, S, +, \cdot, <)$, o tipo parcial $p(x) = \{x > \underline{n} : n \in \mathbb{N}\}$ é finitamente satisfatível sobre $\emptyset$, então se estende a um 1-tipo completo não isolado $q \in S_1(\emptyset)$ omitido pelo modelo padrão $\mathbb{N}$ (embora realizado em toda extensão elementar não padrão). De fato, pelo Teorema da Omissão de Tipos, qualquer coleção enumerável de tipos não isolados sobre uma teoria enumerável pode ser simultaneamente omitida por um modelo enumerável.

### Erro comum

Estudantes frequentemente confundem **tipos isolados** com **tipos realizados**. Todo tipo isolado sobre $A \subseteq M$ *deve* ser realizado em $\mathcal{M}$ (já que $\mathcal{M} \models \exists \bar{x}\,\theta(\bar{x})$), mas a recíproca é falsa: em $(\mathbb{R}, <)$ sobre $A = \mathbb{Q}$, o tipo de $\sqrt{2}$ é realizado por $\sqrt{2} \in \mathbb{R}$, mas é não isolado porque nenhuma desigualdade racional isolada isola $\sqrt{2}$.

## Conceitos relacionados

Esta lição se baseia em Eliminação de quantificadores e Relações, funções e partições. Ela fornece a base para Modelos saturados.
