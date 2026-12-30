# Teorema da completude de Gödel

A correção nos garante que derivações formais nunca produzem falsidades semânticas, mas deixa em aberto uma questão mais profunda: nossas regras sintáticas finitas são fortes o suficiente para provar *toda* consequência semântica? Kurt Gödel provou em 1929 que, para a lógica de primeira ordem, a resposta é sim — a derivabilidade sintática $\Gamma \vdash \varphi$ coincide exatamente com a consequência semântica $\Gamma \models \varphi$. A prova de Leon Henkin, de 1949, constrói um modelo diretamente a partir da sintaxe, adicionando constantes testemunhas, transformando teorias consistentes em modelos canônicos de termos.

## Teorema da existência de modelo e extensões maximamente consistentes

Pela equivalência de refutação, a completude ($\Gamma \models \varphi \implies \Gamma \vdash \varphi$) é equivalente ao **Teorema da Existência de Modelo**: todo conjunto sintaticamente consistente de sentenças de primeira ordem $\Gamma$ tem um modelo $\mathcal{M} \models \Gamma$. Para construir $\mathcal{M}$, estende-se $\Gamma$ a um conjunto **maximamente consistente** $\Delta \supseteq \Gamma$ (para toda sentença $\sigma$, ou $\sigma \in \Delta$ ou $\neg\sigma \in \Delta$). Em uma linguagem enumerável, enumerar todas as sentenças $\sigma_0, \sigma_1, \dots$ e adicionar $\sigma_n$ sempre que consistente produz $\Delta$ (lema de Lindenbaum); em linguagens não enumeráveis, o lema de Zorn substitui a enumeração.

## Testemunhas de Henkin e estruturas canônicas de termos

Um conjunto maximamente consistente por si só não garante que toda sentença existencial $\exists x\,\varphi(x) \in \Delta$ tenha uma testemunha nomeada na linguagem. A construção de Henkin amplia a assinatura $\mathcal{L}$ adicionando um novo símbolo de constante $c_\varphi$ para cada fórmula $\varphi(x)$ com uma variável livre e acrescentando o **axioma de Henkin** $\exists x\,\varphi(x) \to \varphi(c_\varphi)$. Iterar isso ao longo de $\omega$ etapas produz uma linguagem rica em testemunhas $\mathcal{L}^*$ e uma **teoria de Henkin** maximamente consistente $\Delta^* \supseteq \Gamma$. No conjunto $T$ dos $\mathcal{L}^*$-termos fechados, a relação $t_1 \sim t_2 \iff (t_1 = t_2) \in \Delta^*$ é uma relação de equivalência compatível com todos os símbolos de função e de relação.

## Lema da verdade e equivalência exata entre sintaxe e semântica

O quociente $M = T/{\sim}$ torna-se uma $\mathcal{L}^*$-estrutura $\mathcal{M}$ definindo $c^{\mathcal{M}} = [c]$, $f^{\mathcal{M}}([t_1], \dots, [t_n]) = [f(t_1, \dots, t_n)]$ e $([t_1], \dots, [t_n]) \in R^{\mathcal{M}} \iff R(t_1, \dots, t_n) \in \Delta^*$. Como $\Delta^*$ é maximamente consistente e tem testemunhas de Henkin, a indução sobre a complexidade das fórmulas prova o **Lema da Verdade**: $\mathcal{M} \models \sigma \iff \sigma \in \Delta^*$ para toda $\mathcal{L}^*$-sentença $\sigma$. Restringir $\mathcal{M}$ de volta à assinatura original $\mathcal{L}$ produz um modelo de $\Gamma$ de cardinalidade no máximo $|\mathcal{L}| + \aleph_0$.

## Definição

Seja $\mathcal{L}$ uma linguagem de primeira ordem e $\Delta$ um conjunto de $\mathcal{L}$-sentenças.
1. $\Delta$ é **maximamente consistente** se $\Delta$ é consistente e, para toda $\mathcal{L}$-sentença $\sigma$, ou $\sigma \in \Delta$ ou $\neg\sigma \in \Delta$.
2. $\Delta$ tem a **propriedade de Henkin (testemunha)** se, para toda fórmula $\varphi(x)$ com no máximo $x$ livre, existe um termo fechado (ou constante) $c$ de $\mathcal{L}$ tal que $(\exists x\,\varphi(x) \to \varphi(c)) \in \Delta$.
3. A **estrutura canônica de termos** $\mathcal{M}(\Delta)$ tem domínio $\{[t] : t \text{ é um } \mathcal{L}\text{-termo fechado}\}$ módulo $(t_1 = t_2) \in \Delta$.

## Teorema

**Teorema da Completude de Gödel.** Seja $\Gamma$ um conjunto de sentenças e $\varphi$ uma sentença em uma linguagem de primeira ordem $\mathcal{L}$. Então $\Gamma \models \varphi$ se e somente se $\Gamma \vdash \varphi$. Equivalentemente, $\Gamma$ é sintaticamente consistente se e somente se $\Gamma$ tem um modelo.

## Prova

A correção fornece a direção inversa. Para a completude, suponha $\Gamma \not\vdash \varphi$; então $\Gamma_0 = \Gamma \cup \{\neg\varphi\}$ é sintaticamente consistente. Defina uma cadeia ascendente de linguagens $\mathcal{L}_0 = \mathcal{L} \subseteq \mathcal{L}_1 \subseteq \dots$ em que $\mathcal{L}_{k+1}$ adiciona uma nova constante $c_\psi$ para cada $\mathcal{L}_k$-fórmula $\psi(x)$ com uma variável livre, e defina $\Gamma_{k+1} = \Gamma_k \cup \{\exists x\,\psi(x) \to \psi(c_\psi)\}$. Cada axioma de Henkin é conservativo: se $\Gamma_k \cup \{\exists x\,\psi(x) \to \psi(c_\psi)\} \vdash \bot$, então, como $c_\psi$ é nova, a generalização universal dá $\Gamma_k \vdash \forall y\,\neg(\exists x\,\psi(x) \to \psi(y))$, donde $\Gamma_k \vdash \exists x\,\psi(x)$ e $\Gamma_k \vdash \forall y\,\neg\psi(y)$, contradizendo a consistência de $\Gamma_k$. Assim, $\Gamma_\omega = \bigcup_k \Gamma_k$ é consistente em $\mathcal{L}^* = \bigcup_k \mathcal{L}_k$. Pelo lema de Lindenbaum, estenda $\Gamma_\omega$ a uma $\mathcal{L}^*$-teoria maximamente consistente $\Delta^*$, que automaticamente mantém a propriedade de Henkin. Forme a estrutura quociente de termos $\mathcal{M} = \mathcal{M}(\Delta^*)$. Por indução sobre a complexidade das $\mathcal{L}^*$-sentenças: os casos atômicos valem pela definição de $\mathcal{M}$; a negação e a conjunção valem pela consistência maximal; para $\exists x\,\psi(x)$, se $\mathcal{M} \models \exists x\,\psi(x)$ então $\mathcal{M} \models \psi([t])$ para algum termo fechado $t$, logo $\psi(t) \in \Delta^*$ pela hipótese de indução e $\exists x\,\psi(x) \in \Delta^*$ pela introdução do existencial; reciprocamente, se $\exists x\,\psi(x) \in \Delta^*$, o axioma de Henkin dá $\psi(c_\psi) \in \Delta^*$, logo $\mathcal{M} \models \psi([c_\psi])$ pela hipótese de indução e, portanto, $\mathcal{M} \models \exists x\,\psi(x)$. Como $\Gamma \cup \{\neg\varphi\} \subseteq \Delta^*$, a redução $\mathcal{M}|_{\mathcal{L}}$ modela $\Gamma$ e falsifica $\varphi$, logo $\Gamma \not\models \varphi$.

## Exemplo resolvido

Considere um fragmento proposicional finito com $n = 4$ proposições atômicas e um conjunto de premissas consistente que fixa $P_1 \land (P_2 \to P_3)$. Uma extensão maximamente consistente escolhe um valor de verdade para cada átomo de forma consistente com as premissas: $P_1$ é forçado verdadeiro (1 escolha), $(P_2, P_3)$ tem 3 linhas válidas de 4 ($(0, 0), (0, 1), (1, 1)$) e $P_4$ é irrestrito (2 escolhas), dando $1 \cdot 3 \cdot 2 = 6$ extensões maximamente consistentes (e, equivalentemente, 6 modelos distintos de atribuição de verdade). Em um quociente de Henkin de primeira ordem com $m = 5$ termos fechados particionados em $k = 3$ classes de equivalência por sentenças de igualdade em $\Delta^*$, o domínio canônico resultante $T/{\sim}$ tem cardinalidade exata 3.

## Contraexemplo

A completude falha para a **lógica de segunda ordem** sob a semântica padrão (em que os quantificadores de segunda ordem percorrem todos os subconjuntos do domínio). A aritmética de Peano de segunda ordem é categórica — seu único modelo a menos de isomorfismo é $(\mathbb{N}, 0, S, +, \cdot)$ —, de modo que toda sentença aritmética verdadeira é consequência semântica desses finitos axiomas. Pelo Primeiro Teorema da Incompletude de Gödel, o conjunto das sentenças aritméticas verdadeiras não é recursivamente enumerável; logo, nenhum sistema de prova correto e efetivamente verificável pode ser completo para a lógica de segunda ordem padrão.

### Erro comum

Muitos estudantes confundem a **completude semântica** da lógica de primeira ordem (toda consequência lógica é demonstrável: $\Gamma \models \varphi \implies \Gamma \vdash \varphi$) com a **completude sintática** de uma teoria $T$ (para toda sentença $\sigma$, ou $T \vdash \sigma$ ou $T \vdash \neg\sigma$). O Teorema da Completude de Gödel se aplica à lógica de primeira ordem como arcabouço dedutivo; o Teorema da Incompletude de Gödel diz que teorias específicas como a aritmética de Peano são sintaticamente incompletas, ou seja, algumas sentenças são verdadeiras em alguns modelos de PA e falsas em outros.

## Conceitos relacionados

Esta lição se baseia na Correção dos sistemas de prova e na Prova por contradição. Ela fornece a base para o Teorema da Compacidade e para Teorias decidíveis e completas.
