# Cobertura dupla SU(2) de SO(3) e representações espinoriais

Uma rotação tridimensional de $2\pi$ retorna todo vetor clássico a si mesmo, mas a função de onda de um elétron de spin $1/2$ adquire um sinal negativo sob uma rotação de $2\pi$ e requer uma rotação de $4\pi$ para retornar ao seu vetor inicial. Esse fenômeno físico é consequência direta da topologia: o grupo de rotações $\mathrm{SO}(3)$ não é simplesmente conexo ($\pi_1(\mathrm{SO}(3)) \cong \mathbb{Z}_2$); sua cobertura dupla universal simplesmente conexa é $\mathrm{SU}(2) \cong S^3$. Pelo teorema de Bargmann, as representações unitárias projetivas de $\mathrm{SO}(3)$ correspondem exatamente às representações unitárias ordinárias de $\mathrm{SU}(2)$, indexadas por spin inteiro e semi-inteiro $j \in \{0, \frac{1}{2}, 1, \frac{3}{2}, \dots\}$.

## Ação adjunta sobre matrizes hermitianas de traço nulo

Identifique $\mathbb{R}^3$ com o espaço vetorial real tridimensional $\mathcal{H}_0 = \{X \in M_2(\mathbb{C}) : X^{*} = X,\; \operatorname{Tr}(X) = 0\}$ via $\mathbf{x} = (x_1, x_2, x_3) \mapsto X(\mathbf{x}) = \mathbf{x}\cdot\boldsymbol{\sigma} = \begin{pmatrix} x_3 & x_1 - ix_2 \\ x_1 + ix_2 & -x_3 \end{pmatrix}$, onde $\sigma_1, \sigma_2, \sigma_3$ são as matrizes de Pauli. Observe que $\det X(\mathbf{x}) = -(x_1^2 + x_2^2 + x_3^2) = -|\mathbf{x}|^2$. Para qualquer $U \in \mathrm{SU}(2)$, a conjugação $X \mapsto U X U^{-1}$ preserva a hermiticidade, o traço nulo e o determinante, de modo que induz uma isometria linear $\Phi(U) \in \mathrm{SO}(3)$ com núcleo $\{I, -I\}$.

## Representações irredutíveis de SU(2) e autovalores de Casimir

Como $\mathrm{SU}(2)$ é compacto e simplesmente conexo, suas representações unitárias irredutíveis de dimensão finita $D^{(j)}$ são classificadas por um único **spin** semi-inteiro $j \in \frac{1}{2}\mathbb{Z}_{\ge 0}$, realizadas explicitamente em polinômios homogêneos de grau $2j$ em duas variáveis complexas $(z_1, z_2)$ com dimensão $\dim D^{(j)} = 2j + 1$. Os geradores do momento angular $J_1, J_2, J_3$ satisfazem $[J_a, J_b] = i\varepsilon_{abc} J_c$ (em unidades $\hbar = 1$); o **operador de Casimir** quadrático $J^2 = J_1^2 + J_2^2 + J_3^2$ atua sobre $D^{(j)}$ como o escalar $j(j+1)I$, enquanto $J_3$ tem espectro $m \in \{-j, -j+1, \dots, j\}$.

## Representações tensoriais unívocas versus representações espinoriais bivalentes

Avaliar $D^{(j)}$ no elemento central $-I = e^{-2\pi i J_3} \in \mathrm{SU}(2)$ fornece $D^{(j)}(-I) = (-1)^{2j} I$. Quando $j$ é inteiro, $D^{(j)}(-I) = +I$, de modo que $D^{(j)}$ desce para uma representação unívoca genuína de $\mathrm{SO}(3)$ (escalares, vetores, tensores). Quando $j$ é semi-inteiro ($j = 1/2, 3/2, \dots$), $D^{(j)}(-I) = -I$, produzindo uma **representação espinorial** que é estritamente projetiva sobre $\mathrm{SO}(3)$ e requer uma rotação de $4\pi$ para atuar como a identidade.

## Definição

O **grupo especial unitário** $\mathrm{SU}(2) = \{U \in M_2(\mathbb{C}) : U^{*}U = I,\; \det U = 1\}$ é difeomorfo à três-esfera $S^3$ via $U = \begin{pmatrix} \alpha & -\bar{\beta} \\ \beta & \bar{\alpha} \end{pmatrix}$ com $|\alpha|^2 + |\beta|^2 = 1$. O **homomorfismo de cobertura dupla** $\Phi \colon \mathrm{SU}(2) \to \mathrm{SO}(3)$ é definido por
$$U(\mathbf{x}\cdot\boldsymbol{\sigma})U^{-1} = \bigl(\Phi(U)\mathbf{x}\bigr)\cdot\boldsymbol{\sigma}.$$

## Teorema

**Teorema da Cobertura Dupla Universal.** A aplicação $\Phi \colon \mathrm{SU}(2) \to \mathrm{SO}(3)$ é um homomorfismo sobrejetor de grupos de Lie com $\ker(\Phi) = \{I, -I\} \cong \mathbb{Z}_2$, induzindo um isomorfismo de álgebras de Lie $\mathfrak{su}(2) \cong \mathfrak{so}(3)$. Consequentemente $\mathrm{SO}(3) \cong \mathrm{SU}(2)/\{\pm I\} \cong \mathbb{RP}^3$ e $\pi_1(\mathrm{SO}(3)) \cong \mathbb{Z}_2$.

## Demonstração

Para qualquer $U \in \mathrm{SU}(2)$ e $X = \mathbf{x}\cdot\boldsymbol{\sigma} \in \mathcal{H}_0$, a matriz $U X U^{-1}$ é hermitiana (pois $U^{-1} = U^{*}$) e de traço nulo ($\operatorname{Tr}(UXU^{-1}) = \operatorname{Tr}(X) = 0$), de modo que $U X U^{-1} = \mathbf{y}\cdot\boldsymbol{\sigma}$ define uma aplicação linear $\Phi(U) \colon \mathbb{R}^3 \to \mathbb{R}^3$. Como $\det(UXU^{-1}) = \det X$, temos $|\Phi(U)\mathbf{x}|^2 = |\mathbf{x}|^2$, ou seja, $\Phi(U) \in \mathrm{O}(3)$. Como $\mathrm{SU}(2) \cong S^3$ é conexo e $\Phi(I) = I$ tem determinante $+1$, a continuidade força $\Phi(U) \in \mathrm{SO}(3)$. Além disso, $\Phi(UV) = \Phi(U)\Phi(V)$ porque $(UV)X(UV)^{-1} = U(VXV^{-1})U^{-1}$.

Para encontrar $\ker(\Phi)$, suponha $U \sigma_a U^{-1} = \sigma_a$ para $a = 1, 2, 3$. Como $\{I, \sigma_1, \sigma_2, \sigma_3\}$ gera $M_2(\mathbb{C})$, $U$ comuta com todas as matrizes $2 \times 2$, de modo que, pelo lema de Schur, $U = \lambda I$. Exigir $\det U = \lambda^2 = 1$ fornece $\lambda = \pm 1$, logo $\ker(\Phi) = \{I, -I\}$.

Para a sobrejetividade, calcule $\Phi$ em subgrupos a um parâmetro $U_a(\theta) = \exp(-i\frac{\theta}{2}\sigma_a) = \cos(\theta/2)I - i\sin(\theta/2)\sigma_a$. Para $a = 3$, usando $\sigma_3\sigma_1 = i\sigma_2$:
$$U_3(\theta)\sigma_1 U_3(\theta)^{-1} = \bigl(\cos\tfrac{\theta}{2} - i\sin\tfrac{\theta}{2}\sigma_3\bigr)^2 \sigma_1 = (\cos\theta - i\sin\theta\,\sigma_3)\sigma_1 = \cos\theta\,\sigma_1 + \sin\theta\,\sigma_2,$$
de modo que $\Phi(U_3(\theta))$ é uma rotação anti-horária de $\theta$ em torno do eixo $z$ (e de forma análoga para $x$ e $y$). Como os ângulos de Euler geram todo elemento de $\mathrm{SO}(3)$ como produto de rotações em torno dos eixos $z$ e $x$, $\Phi$ é sobrejetora. Como $\mathrm{SU}(2) \cong S^3$ é simplesmente conexo e $\ker\Phi \cong \mathbb{Z}_2$ é discreto, $\Phi$ é a cobertura universal 2-para-1 e $\pi_1(\mathrm{SO}(3)) \cong \mathbb{Z}_2$.

## Exemplo resolvido

Considere a representação irredutível de spin $j = 3/2$, $D^{(3/2)}$, de $\mathrm{SU}(2)$. Sua dimensão no espaço de Hilbert é $2j + 1 = 2(3/2) + 1 = 4$, com autovalores de $J_3$ dados por $m \in \{-3/2, -1/2, +1/2, +3/2\}$. Seu autovalor de Casimir é
$$j(j + 1) = \frac{3}{2}\cdot\frac{5}{2} = \frac{15}{4} = 3,75.$$
Sob uma rotação de $2\pi$ em torno do eixo $z$, $U_3(2\pi) = \exp(-i\pi\sigma_3) = -I$, que atua sobre $D^{(3/2)}$ como $(-1)^{2(3/2)}I_4 = -I_4$. Em contrapartida, sob a decomposição em produto tensorial $D^{(3/2)} \otimes D^{(1/2)} \cong D^{(2)} \oplus D^{(1)}$, as dimensões conferem como $4 \times 2 = 5 + 3 = 8$; ambas as parcelas têm spin inteiro, de modo que $-I$ atua como $+I$ sobre o espaço composto de duas partículas.

## Contraexemplo

A aplicação de recobrimento $\Phi \colon \mathrm{SU}(2) \to \mathrm{SO}(3)$ **não** admite uma seção global contínua $s \colon \mathrm{SO}(3) \to \mathrm{SU}(2)$ com $\Phi \circ s = \mathrm{id}_{\mathrm{SO}(3)}$. Se existisse um homomorfismo contínuo (ou mesmo uma seção contínua) $s$, a aplicação induzida $s_* \colon \pi_1(\mathrm{SO}(3)) \to \pi_1(\mathrm{SU}(2)) = 0$ satisfaria $\Phi_* \circ s_* = \mathrm{id}_{\mathbb{Z}_2}$, o que é impossível, pois $\mathbb{Z}_2$ não pode fatorar através do grupo trivial. Consequentemente, representações de spin semi-inteiro NUNCA podem ser convertidas em representações unívocas contínuas de $\mathrm{SO}(3)$ por qualquer escolha engenhosa de fase.

### Erro comum

Estudantes às vezes pensam que $\mathrm{SU}(2)$ e $\mathrm{SO}(3)$ são isomorfos como grupos de Lie porque suas álgebras de Lie $\mathfrak{su}(2) \cong \mathfrak{so}(3)$ são isomorfas. O isomorfismo local de álgebras de Lie determina apenas a cobertura universal simplesmente conexa; globalmente, $\mathrm{SU}(2) \cong S^3$ tem centro trivial quocientado por $\mathbb{Z}_2$ para dar $\mathrm{SO}(3) \cong \mathbb{RP}^3$, razão pela qual spins semi-inteiros existem para $\mathrm{SU}(2)$, mas apenas spins inteiros existem como representações ordinárias de $\mathrm{SO}(3)$.

## Conceitos relacionados

Esta lição baseia-se em Representações projetivas e extensões centrais, Spin meio do elétron e matrizes de Pauli e Grupos de Lie matriciais. Ela fornece a base para Estrutura do grupo de Lorentz e cobertura SL(2,C) e Operadores tensoriais esféricos e o teorema de Wigner-Eckart.
