# Representações projetivas e extensões centrais

Como o teorema de Wigner determina o representante unitário $U(g)$ de cada simetria $g \in G$ apenas a menos de um fator de fase, compor dois elementos do grupo $g_1$ e $g_2$ não precisa satisfazer a lei de grupo estrita $U(g_1)U(g_2) = U(g_1 g_2)$: em vez disso, obedece a $U(g_1)U(g_2) = \omega(g_1, g_2) U(g_1 g_2)$ para um multiplicador de fase $\omega(g_1, g_2) \in \mathrm{U}(1)$. Tais representações projetivas não são um incômodo matemático; são a origem exata do spin semi-inteiro para $\mathrm{SO}(3)$ e da massa como carga central no grupo de Galilei! Classificá-las via cohomologia de grupos $H^2(G, \mathrm{U}(1))$ e o teorema de Bargmann reduz representações projetivas a representações unitárias ordinárias de uma extensão central $\widehat{G}$.

## 2-cociclos multiplicadores e equivalência projetiva

A associatividade $(U(g_1)U(g_2))U(g_3) = U(g_1)(U(g_2)U(g_3))$ impõe a **identidade de 2-cociclo** sobre a função de fase $\omega \colon G \times G \to \mathrm{U}(1)$:
$$\omega(g_1, g_2)\,\omega(g_1 g_2, g_3) = \omega(g_1, g_2 g_3)\,\omega(g_2, g_3).$$
Redefinir as fases de cada representante por $\tilde{U}(g) = \lambda(g) U(g)$ ($\lambda \colon G \to \mathrm{U}(1)$) altera o multiplicador por um **2-cobordo**: $\tilde{\omega}(g_1, g_2) = \frac{\lambda(g_1)\lambda(g_2)}{\lambda(g_1 g_2)}\omega(g_1, g_2)$. Uma representação projetiva se levanta a uma representação linear ordinária de $G$ se e somente se $\omega$ é um cobordo, isto é, sua classe $[\omega]$ é trivial no segundo grupo de cohomologia $H^2(G, \mathrm{U}(1))$.

## Extensões centrais e levantamento a representações ordinárias

Todo 2-cociclo $\omega$ constrói uma **extensão central** $G_\omega = \mathrm{U}(1) \times_\omega G$ com multiplicação $(z_1, g_1)(z_2, g_2) = (z_1 z_2 \omega(g_1, g_2),\, g_1 g_2)$, encaixando-se na sequência exata curta $1 \to \mathrm{U}(1) \to G_\omega \to G \to 1$ com $\mathrm{U}(1)$ dentro do centro de $G_\omega$. Definir $\widehat{U}(z, g) = z U(g)$ transforma a representação projetiva $U$ de $G$ em uma representação unitária legítima de $G_\omega$.

## Teorema de Bargmann e cargas centrais da álgebra de Lie

Para um grupo de Lie conexo $G$ com álgebra de Lie $\mathfrak{g}$, as obstruções projetivas se dividem em duas partes: uma **obstrução topológica** medida por $\pi_1(G)$ (eliminada passando ao grupo de recobrimento universal $\widetilde{G}$, como $\mathrm{SU}(2) \to \mathrm{SO}(3)$) e uma **obstrução algébrica** medida pela cohomologia da álgebra de Lie $H^2(\mathfrak{g}, \mathbb{R})$ (cargas centrais em $[X, Y] = Z + c(X, Y)I$, como $[Q, P] = i\hbar I$ na álgebra de Heisenberg ou a massa $m$ na álgebra de Galilei). O teorema de Bargmann prova que, se $G$ é simplesmente conexo e $H^2(\mathfrak{g}, \mathbb{R}) = 0$ (o que vale para todo grupo de Lie semissimples como $\mathrm{SU}(2)$ e $\mathrm{SL}(2, \mathbb{C})$), toda representação projetiva contínua se levanta a uma representação unitária ordinária de $G$.

## Definição

Uma **representação unitária projetiva** de um grupo $G$ em um espaço de Hilbert $\mathcal{H}$ é uma aplicação $U \colon G \to \mathrm{U}(\mathcal{H})$ tal que $U(e) = I$ e
$$U(g_1)U(g_2) = \omega(g_1, g_2) U(g_1 g_2) \qquad \text{para todo }g_1, g_2 \in G,$$
onde o **2-cociclo** (multiplicador de Schur) $\omega \colon G \times G \to \mathrm{U}(1)$ satisfaz $\omega(g_1, g_2)\omega(g_1 g_2, g_3) = \omega(g_1, g_2 g_3)\omega(g_2, g_3)$. Uma **extensão central** de $G$ por um grupo abeliano $A$ é um grupo $\widehat{G}$ com sequência exata $1 \to A \xrightarrow{i} \widehat{G} \xrightarrow{\pi} G \to 1$ tal que $i(A) \subset Z(\widehat{G})$.

## Teorema

**Teorema do Levantamento por Extensão Central (Schur-Bargmann).** Seja $U \colon G \to \mathrm{U}(\mathcal{H})$ uma representação unitária projetiva com 2-cociclo $\omega$. Então:
1. $G_\omega = \mathrm{U}(1) \times G$ com produto $(z_1, g_1)\cdot(z_2, g_2) = (z_1 z_2 \omega(g_1, g_2), g_1 g_2)$ é uma extensão central de $G$ por $\mathrm{U}(1)$ e $\widehat{U}(z, g) = z U(g)$ é uma representação unitária ordinária de $G_\omega$.
2. $U$ é equivalente a menos de fase a uma representação unitária ordinária de $G$ se e somente se existe $\lambda \colon G \to \mathrm{U}(1)$ com $\omega(g_1, g_2) = \lambda(g_1 g_2)\lambda(g_1)^{-1}\lambda(g_2)^{-1}$.

## Demonstração

Para (1), verifique a associatividade de $G_\omega$:
$$\bigl((z_1, g_1)(z_2, g_2)\bigr)(z_3, g_3) = \bigl(z_1 z_2 z_3\,\omega(g_1, g_2)\omega(g_1 g_2, g_3),\; g_1 g_2 g_3\bigr),$$
$$(z_1, g_1)\bigl((z_2, g_2)(z_3, g_3)\bigr) = \bigl(z_1 z_2 z_3\,\omega(g_2, g_3)\omega(g_1, g_2 g_3),\; g_1 g_2 g_3\bigr).$$
A igualdade vale para todas as triplas precisamente porque $\omega$ satisfaz a identidade de 2-cociclo. Como $\omega(e, g) = \omega(g, e) = 1$ (de $U(e) = I$), $(1, e)$ é o elemento neutro, $(z, g)^{-1} = (z^{-1}\omega(g, g^{-1})^{-1}, g^{-1})$ e $(z, e)$ comuta com todo $(w, g)$, colocando $\mathrm{U}(1) \times \{e\}$ em $Z(G_\omega)$. Por fim,
$$\widehat{U}(z_1, g_1)\widehat{U}(z_2, g_2) = z_1 z_2 U(g_1)U(g_2) = z_1 z_2 \omega(g_1, g_2) U(g_1 g_2) = \widehat{U}\bigl((z_1, g_1)(z_2, g_2)\bigr),$$
logo $\widehat{U}$ é um homomorfismo de grupos em $\mathrm{U}(\mathcal{H})$.

Para (2), se $\tilde{U}(g) = \lambda(g)U(g)$ é uma representação ordinária, então $\lambda(g_1)\lambda(g_2)U(g_1)U(g_2) = \lambda(g_1 g_2)U(g_1 g_2)$; cancelando $U(g_1 g_2)$ obtém-se $\omega(g_1, g_2) = \lambda(g_1 g_2)\lambda(g_1)^{-1}\lambda(g_2)^{-1}$. Reciprocamente, multiplicar $U(g)$ por $\lambda(g)$ cancela $\omega$ e fornece $\tilde{U}(g_1)\tilde{U}(g_2) = \tilde{U}(g_1 g_2)$.

## Exemplo resolvido

Considere o grupo abeliano $G = \mathbb{Z}_2 \times \mathbb{Z}_2 = \{(a, b) : a, b \in \{0, 1\}\}$ representado em $\mathbb{C}^2$ pelas matrizes de Pauli: $U(0, 0) = I$, $U(1, 0) = \sigma_x$, $U(0, 1) = \sigma_z$ e $U(1, 1) = \sigma_x\sigma_z = -i\sigma_y$. Calcule o multiplicador $\omega(g_1, g_2)$:
$$U(0, 1)U(1, 0) = \sigma_z \sigma_x = -\sigma_x \sigma_z = -U(1, 1) \implies \omega((0, 1), (1, 0)) = -1,$$
enquanto $\omega((1, 0), (0, 1)) = +1$. Observe que, para qualquer cobordo $\delta\lambda(g_1, g_2) = \frac{\lambda(g_1)\lambda(g_2)}{\lambda(g_1 g_2)}$ em um grupo *abeliano* $G$, $\delta\lambda(g_1, g_2) = \delta\lambda(g_2, g_1)$ é simétrico! Como $\omega((1, 0), (0, 1)) / \omega((0, 1), (1, 0)) = -1 \neq 1$, nenhuma redefinição de fase pode eliminar $\omega$: os operadores de Pauli formam uma representação projetiva genuinamente não trivial de $\mathbb{Z}_2 \times \mathbb{Z}_2$, que se levanta à extensão central diedral/de Pauli de 8 elementos.

## Contraexemplo

Para o grupo abeliano não compacto $G = \mathbb{R}^2$ das translações no espaço de fase $(a, b)$ agindo sobre $L^2(\mathbb{R})$ pelos operadores de Weyl $W(a, b) = e^{i(aQ + bP)/\hbar}$, temos $W(a_1, b_1)W(a_2, b_2) = \exp\!\left(\frac{i}{2\hbar}(a_1 b_2 - a_2 b_1)\right) W(a_1 + a_2, b_1 + b_2)$. Ainda que $\mathbb{R}^2$ seja **simplesmente conexo** ($\pi_1(\mathbb{R}^2) = 0$), $H^2(\mathbb{R}^2, \mathbb{R}) \cong \mathbb{R} \neq 0$, de modo que o teorema do levantamento de Bargmann NÃO trivializa este cociclo: o multiplicador simplético $e^{\frac{i}{2\hbar}(a_1 b_2 - a_2 b_1)}$ é estritamente não trivial e força a extensão central de Heisenberg!

### Erro comum

Os estudantes frequentemente lembram apenas da metade topológica do teorema de Bargmann ("passe ao recobrimento universal $\widetilde{G}$") e esquecem a condição de cohomologia da álgebra de Lie $H^2(\mathfrak{g}, \mathbb{R}) = 0$. O grupo de Galilei e as translações de $\mathbb{R}^2$ permanecem obstruídos mesmo em seus recobrimentos universais porque suas álgebras de Lie admitem cargas centrais não triviais (massa $m$ e constante de Planck $\hbar$, respectivamente).

## Conceitos relacionados

Esta aula se baseia no teorema de Wigner sobre transformações de simetria e em homomorfismos de grupos de Lie e no funtor de Lie. Ela fornece a base para o recobrimento duplo SU(2) de SO(3) e para as representações espinoriais.
