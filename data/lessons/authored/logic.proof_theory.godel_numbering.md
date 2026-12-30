# Numeração de Gödel e diagonalização

A numeração de Gödel transforma sintaxe em aritmética. A cada símbolo, fórmula e prova de uma linguagem formal é atribuído um número natural de modo efetivamente computável e unicamente decodificável, de modo que operações sintáticas como substituição, verificação de que uma sequência é uma prova e formação da negação de uma fórmula tornam-se operações numéricas primitivas recursivas. Uma vez que a sintaxe é representada por números, o lema da diagonal constrói uma sentença que se refere ao seu próprio código, e essa autorreferência é o mecanismo por trás dos teoremas da incompletude, do teorema da indefinibilidade de Tarski e do teorema de Löb.

## Codificação de sequências finitas por potências de primos

Uma **numeração de Gödel** de uma linguagem formal com alfabeto de símbolos $\Sigma$ é uma função injetora computável $\ulcorner \cdot \urcorner$ de cadeias finitas sobre $\Sigma$ em $\mathbb{N}$ cuja imagem e inversa são computáveis por funções primitivas recursivas. A escolha clássica fixa um primo para cada símbolo, digamos $p_0 = 2, p_1 = 3, p_2 = 5, \dots$, e codifica uma cadeia $s_0 s_1 \cdots s_{k-1}$ por
$$\ulcorner s_0 \cdots s_{k-1} \urcorner = \prod_{i < k} p_{i}^{\ulcorner s_i \urcorner + 1},$$
com uma convenção de expoente inicial para distinguir cadeias de comprimentos diferentes e cadeias vazias. A fatoração única em primos recupera o comprimento e cada expoente de símbolo, de modo que as funções de decodificação são primitivas recursivas. Por exemplo, atribuindo códigos de símbolo $1, 2, 3$ a três símbolos e usando os primos $2, 3, 5$, a cadeia $(1, 2, 3)$ tem código
$$2^{1+1} \cdot 3^{2+1} \cdot 5^{3+1} = 4 \cdot 27 \cdot 625 = 67500.$$
Como o expoente de cada primo é positivo, expoentes nulos à direita estão ausentes e o comprimento é o número de fatores primos distintos no código.

A codificação por potências de primos não é a única opção, mas tem as duas propriedades necessárias para a aritmetização. Primeiro, o código de um objeto sintático é computável por uma função primitiva recursiva, e o predicado "«$x$ é o código de uma fórmula bem formada»" é primitivo recursivo. Segundo, a concatenação, a substituição de um numeral em uma fórmula e o predicado de prova $\mathrm{Prf}_T(x, y)$ são primitivos recursivos porque operam sobre finitos expoentes de primos limitados pelos códigos. O conjunto dos códigos de teoremas de uma teoria recursivamente axiomatizada $T$ é, portanto, recursivamente enumerável, já que $T \vdash \varphi$ se, e somente se, $\exists p\,\mathrm{Prf}_T(p, \ulcorner\varphi\urcorner)$.

## O lema da diagonal e a autorreferência

O **lema da diagonal** (também chamado de lema do ponto fixo) afirma que, para toda fórmula $\psi(x)$ da aritmética com uma variável livre, existe uma sentença $\delta$ tal que $T \vdash \delta \leftrightarrow \psi(\overline{\ulcorner\delta\urcorner})$. A prova usa uma função de substituição $\mathrm{sub}(u, v)$ que substitui a variável livre da fórmula codificada por $u$ pelo numeral de $v$, produzindo o código de $\psi(\overline{v})$ quando $u = \ulcorner\psi(x)\urcorner$. Defina a **função diagonal** $d(u) = \mathrm{sub}(u, u)$. Se $d$ é representada por uma fórmula $\mathrm{Diag}(u, v)$ e $\psi(x)$ é dada, seja $\theta(x)$ a fórmula
$$\exists y\,(\mathrm{Diag}(x, y) \land \psi(y)),$$
e seja $k = \ulcorner\theta(x)\urcorner$. Defina $\delta = \theta(\overline{k})$. Então a função diagonal aplicada a $k$ produz $\ulcorner\theta(\overline{k})\urcorner = \ulcorner\delta\urcorner$, de modo que $T$ prova $d(\overline{k}) = \overline{\ulcorner\delta\urcorner}$ e, portanto, $\delta \leftrightarrow \psi(\overline{\ulcorner\delta\urcorner})$.

O lema é um teorema sintático sobre funções representáveis, não um paradoxo. A sentença $\delta$ não contém literalmente a si mesma como subfórmula; ela contém um numeral $\overline{\ulcorner\delta\urcorner}$, e a teoria prova que esse numeral denota o código da sentença. Essa distinção evita a circularidade ao mesmo tempo que realiza o efeito da autorreferência dentro da aritmética de primeira ordem.

## Prova aritmetizada e o predicado de demonstrabilidade

Uma vez que a sintaxe é codificada, a relação $\mathrm{Prf}_T(x, y)$, que significa que $x$ é o número de Gödel de uma prova válida em $T$ da sentença com código $y$, é primitiva recursiva quando os axiomas de $T$ são recursivamente enumeráveis e o sistema de prova é finitamente verificável. Uma prova é uma sequência finita de fórmulas, cada uma das quais é um axioma (verificado por uma enumeração efetiva) ou segue de linhas anteriores por uma regra finitamente verificável; todas essas verificações são laços limitados sobre o código $x$ e usam apenas aritmética $\Delta_0$. O **predicado de demonstrabilidade** é então $\mathrm{Prov}_T(y) \equiv \exists x\,\mathrm{Prf}_T(x, y)$, uma fórmula $\Sigma_1$. O conjunto dos códigos de teoremas $\{y : T \vdash y\}$ é recursivamente enumerável porque se enumeram códigos de provas e se registram suas conclusões, e não é recursivo para teorias fortes consistentes pelo primeiro teorema de Gödel. O predicado de prova também satisfaz as condições de Hilbert-Bernays na metateoria, o que é a ponte para o segundo teorema da incompletude e o teorema de Löb.

## Definição

Seja $T$ uma teoria recursivamente axiomatizável na linguagem da aritmética. (1) Uma **numeração de Gödel** é uma aplicação injetora computável $\ulcorner \cdot \urcorner$ de fórmulas e sequências finitas de fórmulas em $\mathbb{N}$ tal que a imagem e as operações sintáticas básicas (comprimento, concatenação, substituição, negação, verificação de prova) são primitivas recursivas. (2) Uma fórmula $\psi(x)$ é um **predicado de verdade** para uma classe $\mathcal{C}$ de sentenças se, para toda $\varphi \in \mathcal{C}$, $T$ prova $\psi(\overline{\ulcorner\varphi\urcorner}) \leftrightarrow \varphi$. (3) O **lema da diagonal** afirma que, para cada fórmula $\psi(x)$ com no máximo uma variável livre $x$, existe uma sentença $\delta$ com $T \vdash \delta \leftrightarrow \psi(\overline{\ulcorner\delta\urcorner})$.

## Teorema

**Lema da diagonal e a propriedade do ponto fixo.** Seja $T$ uma extensão consistente e recursivamente axiomatizada da aritmética de Robinson $Q$ na linguagem da aritmética, e fixe uma numeração de Gödel com uma função diagonal representável. Para toda fórmula $\psi(x)$ na linguagem de $T$, existe uma sentença $\delta$ de $T$ tal que $T \vdash \delta \leftrightarrow \psi(\overline{\ulcorner\delta\urcorner})$. Além disso, $\delta$ pode ser construída efetivamente a partir do código de $\psi$.

## Prova

Escolha uma função de emparelhamento primitiva recursiva sem pontos fixos e uma numeração de Gödel tal que a função de substituição $\mathrm{sub}(u, v)$ seja primitiva recursiva: $\mathrm{sub}(\ulcorner\varphi(x)\urcorner, m) = \ulcorner\varphi(\overline{m})\urcorner$ para cada fórmula $\varphi(x)$ e numeral $m$. Pelo teorema da representabilidade, $\mathrm{sub}$ é representada em $Q$ por uma fórmula $\mathrm{Sub}(u, v, w)$ que satisfaz, para todos $u, v \in \mathbb{N}$:
$$Q \vdash \forall w\,\bigl(\mathrm{Sub}(\overline{u}, \overline{v}, w) \leftrightarrow w = \overline{\mathrm{sub}(u, v)}\bigr).$$
Defina a função diagonal $d(u) = \mathrm{sub}(u, u)$, representada por $\mathrm{Diag}(u, w) \equiv \mathrm{Sub}(u, u, w)$. Dada $\psi(x)$, seja $\theta(x)$ a fórmula $\exists w\,(\mathrm{Diag}(x, w) \land \psi(w))$ e seja $k = \ulcorner\theta(x)\urcorner$. Seja $\delta = \theta(\overline{k})$. No modelo padrão, $\mathrm{Diag}(\overline{k}, w)$ vale apenas para $w = \overline{d(k)} = \overline{\mathrm{sub}(k, k)}$. Como $\mathrm{sub}(k, k)$ substitui o numeral $k$ pela variável livre $x$ em $\theta(x)$, ele é igual a $\ulcorner\theta(\overline{k})\urcorner = \ulcorner\delta\urcorner$. Como $Q$ prova a identidade de numerais correspondente para $\mathrm{Diag}$ e $Q$ prova que a igualdade de numerais implica substitutividade, $T$ deriva
$$\delta \leftrightarrow \exists w\,(\mathrm{Diag}(\overline{k}, w) \land \psi(w)) \leftrightarrow \psi(\overline{\ulcorner\delta\urcorner}).$$
Todos os passos usam apenas representabilidade em $Q$ e as regras finitárias da lógica de primeira ordem, de modo que a prova é efetiva e produz o ponto fixo diretamente.

## Exemplo resolvido

Use os códigos de símbolo $1, 2, 3$ e os primos $2, 3, 5$ para codificar a cadeia de comprimento três $(1, 2, 3)$. Seu código é $2^2 \cdot 3^3 \cdot 5^4 = 4 \cdot 27 \cdot 625 = 67500$. Decodifique 67500: divida por 2 duas vezes para obter 16875, divida por 3 três vezes para obter $625 = 5^4$. Os expoentes positivos são $2, 3, 4$, de modo que os códigos de símbolo originais são $2 - 1 = 1$, $3 - 1 = 2$ e $4 - 1 = 3$, recuperando a cadeia $(1, 2, 3)$ de forma única. Para uma segunda verificação, se um numeral $\overline{\ulcorner\delta\urcorner}$ é construído a partir do código 42, seu sucessor é 43 e o código do par $(\ulcorner\delta\urcorner, 1)$ sob o emparelhamento $\langle a, b\rangle = 2^a(2b+1)$ tem valoração 2-ádica 42, o que ilustra que a codificação preserva a informação necessária para a decodificação primitiva recursiva. Uma fórmula com $b = 3$ conectivos binários e $u = 2$ conectivos unários tem $2b + u + 1 = 2(3) + 2 + 1 = 9$ nós em sua árvore sintática, uma das quantidades que uma numeração de Gödel deve percorrer.

## Contraexemplo

A diagonalização não está disponível em toda teoria ou em toda codificação. Se se tenta aplicar o lema da diagonal a uma teoria fraca como a teoria da igualdade pura sem aritmética, não há função de substituição representável $d(u)$ porque a linguagem não consegue expressar aritmética de numerais ou recursão primitiva. Do mesmo modo, se a numeração não é injetora, duas fórmulas diferentes podem receber o mesmo código, e a sentença $\delta$ obtida por diagonalização pode se referir a uma fórmula diferente dela mesma; a equivalência $T \vdash \delta \leftrightarrow \psi(\overline{\ulcorner\delta\urcorner})$ então deixa de expressar a autorreferência pretendida. A injetividade e a decodificação efetiva são, portanto, hipóteses do lema, não convenções cosméticas.

### Erro comum

Um erro padrão é pensar que a sentença diagonal $\delta$ é obtida substituindo a própria sentença em sua variável livre, produzindo um objeto sintático infinito. De fato, $\delta = \theta(\overline{k})$ contém apenas o numeral finito $\overline{k} = \overline{\ulcorner\theta(x)\urcorner}$, e a autorreferência ocorre semanticamente porque a teoria prova que esse numeral denota o código de $\delta$. Manter a sintaxe e a codificação metateórica separadas evita a impressão de que o lema da diagonal é circular ou paradoxal.

## Conceitos relacionados

Esta aula se baseia em Representabilidade de funções recursivas e Prova por diagonalização. Ela fornece a base para o primeiro e o segundo teoremas da incompletude de Gödel e para o teorema da indefinibilidade de Tarski.
