# Categoricidade em cardinalidades

Pelo teorema de Löwenheim-Skolem, nenhuma teoria de primeira ordem com um modelo infinito pode ter um modelo único a menos de isomorfismo em todas as cardinalidades. A unicidade estrutural mais forte que a lógica de primeira ordem pode alcançar é a **$\kappa$-categoricidade**: ter um modelo único de cardinalidade $\kappa$ a menos de isomorfismo. A categoricidade governa rigidamente a completude (por meio do teste de Łoś-Vaught) e exibe um dos milagres mais profundos da teoria dos modelos moderna — o Teorema da Categoricidade de Morley, que mostra que a categoricidade em uma única cardinalidade não enumerável força a categoricidade em *toda* cardinalidade não enumerável.

## Categoricidade em kappa e o teste de completude de Łoś-Vaught

Uma teoria $T$ é **$\kappa$-categórica** (para uma cardinalidade $\kappa$) se todos os modelos de $T$ de cardinalidade $\kappa$ são isomorfos entre si. O **teste de Łoś-Vaught** transforma a categoricidade em um critério de completude: se $T$ é uma teoria em uma linguagem enumerável sem modelos finitos e $T$ é $\kappa$-categórica para alguma cardinalidade infinita $\kappa$, então $T$ é **completa**. Intuitivamente, se alguma sentença $\sigma$ fosse independente de $T$, tanto $T \cup \{\sigma\}$ quanto $T \cup \{\neg\sigma\}$ teriam modelos infinitos, logo modelos de tamanho $\kappa$ por Löwenheim-Skolem, contradizendo a $\kappa$-categoricidade.

## Categoricidade enumerável e o teorema de Ryll-Nardzewski

Uma teoria $T$ em uma linguagem enumerável é **$\aleph_0$-categórica** (categórica enumerável) quando todos os seus modelos enumeráveis são isomorfos. Exemplos incluem a DLO (pelo teorema de ida e volta de Cantor), a teoria de um conjunto infinito apenas com igualdade e a teoria de espaços vetoriais infinitos sobre um corpo finito $\mathbb{F}_q$. O **teorema de Ryll-Nardzewski** caracteriza completamente a $\aleph_0$-categoricidade: uma teoria completa $T$ com modelos infinitos é $\aleph_0$-categórica se, e somente se, para todo $n \ge 1$, o número de $n$-tipos $|S_n(T)|$ é finito (equivalentemente, há apenas finitas fórmulas não equivalentes em $n$ variáveis livres módulo $T$).

## Categoricidade não enumerável e o teorema de Morley

A categoricidade não enumerável comporta-se de modo muito diferente da $\aleph_0$-categoricidade. A teoria $\mathrm{ACF}_0$ dos corpos algebricamente fechados de característica 0 *não* é $\aleph_0$-categórica (seus modelos enumeráveis são classificados pelo grau de transcendência $0, 1, 2, \dots, \aleph_0$, dando $\aleph_0$ modelos enumeráveis não isomorfos), mas é **$\kappa$-categórica para toda $\kappa$ não enumerável** porque qualquer modelo não enumerável tem grau de transcendência $\kappa$. Michael Morley provou em 1965 que essa dicotomia é universal: para qualquer teoria completa enumerável $T$, se $T$ é $\kappa$-categórica para *alguma* cardinalidade não enumerável $\kappa$, então $T$ é $\lambda$-categórica para *toda* cardinalidade não enumerável $\lambda$.

## Definição

Seja $T$ uma teoria de primeira ordem em uma linguagem $\mathcal{L}$ e seja $\kappa$ uma cardinalidade.
1. $T$ é **$\kappa$-categórica** se, e somente se, $T$ tem um modelo de cardinalidade $\kappa$ e, sempre que $\mathcal{M}, \mathcal{N} \models T$ satisfazem $|M| = |N| = \kappa$, temos $\mathcal{M} \cong \mathcal{N}$.
2. A **função espectro** $I(T, \kappa)$ é o número de tipos de isomorfismo de modelos de $T$ de cardinalidade $\kappa$; assim, $T$ é $\kappa$-categórica se, e somente se, $I(T, \kappa) = 1$.

## Teorema

**Teste de Łoś-Vaught.** Seja $\mathcal{L}$ uma linguagem de primeira ordem e $T$ uma $\mathcal{L}$-teoria satisfatível sem modelos finitos. Se $T$ é $\kappa$-categórica para alguma cardinalidade infinita $\kappa \ge |\mathcal{L}|$, então $T$ é completa.

## Demonstração

Suponha, por contradição, que $T$ não é completa. Então existe uma $\mathcal{L}$-sentença $\sigma$ tal que nem $T \models \sigma$ nem $T \models \neg\sigma$. Logo, tanto $T_1 = T \cup \{\sigma\}$ quanto $T_2 = T \cup \{\neg\sigma\}$ são satisfatíveis; escolha modelos $\mathcal{M}_1 \models T_1$ e $\mathcal{M}_2 \models T_2$. Como $T$ não tem modelos finitos, tanto $\mathcal{M}_1$ quanto $\mathcal{M}_2$ são infinitos. Aplicando o teorema de Löwenheim-Skolem descendente ou ascendente (usando $\kappa \ge |\mathcal{L}| + \aleph_0$) a cada estrutura, obtemos $\mathcal{N}_1 \equiv \mathcal{M}_1$ e $\mathcal{N}_2 \equiv \mathcal{M}_2$ com $|N_1| = |N_2| = \kappa$. Como $\mathcal{N}_1, \mathcal{N}_2 \models T$ têm ambos cardinalidade $\kappa$, a $\kappa$-categoricidade dá $\mathcal{N}_1 \cong \mathcal{N}_2$, logo $\mathcal{N}_1 \equiv \mathcal{N}_2$. No entanto, $\mathcal{N}_1 \models \sigma$ enquanto $\mathcal{N}_2 \models \neg\sigma$, uma contradição. Portanto, $T$ é completa.

## Exemplo resolvido

Analise os quatro padrões de categoricidade de teorias completas enumeráveis e calcule contagens finitas de $n$-tipos sob Ryll-Nardzewski.
1. **Conjunto puro infinito** ($\mathcal{L} = \emptyset$): categórica em $\aleph_0$ e em toda $\kappa$ não enumerável. Duas $n$-uplas têm o mesmo tipo se, e somente se, compartilham a mesma partição de igualdade, então $|S_n(T)| = B_n$, o $n$-ésimo número de Bell (para $n = 3$, $B_3 = 5$: todos iguais, três divisões 2+1 e todos distintos).
2. **DLO** ($\mathcal{L} = \{<\}$): $\aleph_0$-categórica ($I(\mathrm{DLO}, \aleph_0) = 1$), mas não $\aleph_1$-categórica ($I(\mathrm{DLO}, 2^{\aleph_0}) = 2^{2^{\aleph_0}}$). Em $n$ variáveis, um $n$-tipo completo especifica uma partição ordenada (ordem fraca), dando $F_n$ números de Bell ordenados ($F_2 = 3$: $x_1 < x_2$, $x_1 = x_2$, $x_2 < x_1$; $F_3 = 13$).
3. **$\mathrm{ACF}_0$**: não $\aleph_0$-categórica ($I(\mathrm{ACF}_0, \aleph_0) = \aleph_0$), mas $\kappa$-categórica para toda $\kappa$ não enumerável.
4. **$\mathrm{Th}(\mathbb{Z}, S)$** apenas com sucessor: não $\aleph_0$-categórica (contada pelo número de $\mathbb{Z}$-cadeias: $1, 2, \dots, \aleph_0$), mas $\kappa$-categórica para toda $\kappa$ não enumerável (todo modelo de tamanho $\kappa > \aleph_0$ é uma união de $\kappa$ $\mathbb{Z}$-cadeias disjuntas).

## Contraexemplo

A hipótese **"sem modelos finitos"** no teste de Łoś-Vaught é indispensável. Seja $T$ a teoria de uma relação de equivalência na qual toda classe tem tamanho 2, ou ainda mais simplesmente, a teoria vazia $T = \emptyset$ na linguagem vazia $\mathcal{L} = \emptyset$ apenas com igualdade. Quaisquer dois modelos de $T$ de cardinalidade $\aleph_0$ são isomorfos (qualquer bijeção é um isomorfismo), então $T$ é $\aleph_0$-categórica (e $\kappa$-categórica para toda $\kappa$). No entanto, $T$ *não* é completa, porque tem modelos finitos de tamanho 1, 2, 3 e assim por diante — logo $\exists x\,\exists y\,(x \neq y)$ é independente de $T$.

### Erro comum

Os estudantes frequentemente supõem que a $\aleph_0$-categoricidade implica a categoricidade não enumerável (ou vice-versa). De fato, todas as quatro combinações ocorrem: conjuntos puros (ambas), DLO (apenas $\aleph_0$), $\mathrm{ACF}_0$ (apenas não enumerável) e $\mathrm{Th}(\mathbb{Z}, +, <)$ (nenhuma).

## Conceitos relacionados

Esta lição baseia-se em Equivalência elementar e Conjuntos enumeráveis e não enumeráveis.
