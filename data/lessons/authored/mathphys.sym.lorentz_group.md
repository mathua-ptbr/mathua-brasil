# Estrutura do grupo de Lorentz e recobrimento SL(2,C)

A relatividade especial afirma que as leis da física são invariantes sob transformações lineares do espaço-tempo de Minkowski quadridimensional $(\mathbb{R}^{1,3}, \eta)$ que preservam o intervalo do espaço-tempo $ds^2 = \eta_{\mu\nu}dx^\mu dx^\nu$. O grupo de Lorentz resultante $\mathrm{O}(1, 3)$ é não compacto, divide-se em quatro componentes topológicas desconexas separadas pela paridade e pela reversão temporal; sua componente identidade $\mathrm{SO}^{+}(1, 3)$ tem grupo fundamental $\mathbb{Z}_2$. Assim como $\mathrm{SU}(2)$ recobre duplamente $\mathrm{SO}(3)$ para produzir espinores não relativísticos, o grupo de matrizes complexas $\mathrm{SL}(2, \mathbb{C})$ serve como o recobrimento duplo universal de $\mathrm{SO}^{+}(1, 3)$ e gera espinores de Weyl canhotos e destros.

## Quatro componentes conexas de O(1, 3)

Fixe a convenção de métrica da física de partículas $\eta = \operatorname{diag}(+1, -1, -1, -1)$ (todos os resultados valem identicamente sob $(-, +, +, +)$ com $\eta \to -\eta$). Qualquer $\Lambda \in \mathrm{O}(1, 3)$ obedece $\Lambda^{T}\eta\Lambda = \eta$, o que fornece dois invariantes discretos: $\det(\Lambda) = \pm 1$ e $(\Lambda^0{}_0)^2 = 1 + \sum_{i=1}^3 (\Lambda^i{}_0)^2 \ge 1$, de modo que ou $\Lambda^0{}_0 \ge 1$ (**ortocrono**) ou $\Lambda^0{}_0 \le -1$. Esses dois sinais binários particionam $\mathrm{O}(1, 3)$ em quatro componentes conexas: o **grupo de Lorentz restrito** próprio e ortocrono $\mathrm{SO}^{+}(1, 3)$ ($\det = +1, \Lambda^0{}_0 \ge 1$), mais suas classes laterais pela paridade $P = \operatorname{diag}(1, -1, -1, -1)$, pela reversão temporal $T = \operatorname{diag}(-1, 1, 1, 1)$ e por $PT = -I_4$.

## Recobrimento duplo universal SL(2, C) -> SO+(1, 3)

Identifique um quadrivetor de Minkowski $x = (x^0, x^1, x^2, x^3)$ com a matriz Hermitiana $2 \times 2$ $X(x) = x^0 I + \mathbf{x}\cdot\boldsymbol{\sigma} = \begin{pmatrix} x^0 + x^3 & x^1 - ix^2 \\ x^1 + ix^2 & x^0 - x^3 \end{pmatrix}$. Seu determinante é precisamente a forma quadrática de Minkowski: $\det X(x) = (x^0)^2 - (x^1)^2 - (x^2)^2 - (x^3)^2 = \eta_{\mu\nu}x^\mu x^\nu$. Para todo $A \in \mathrm{SL}(2, \mathbb{C})$, a aplicação de congruência $X \mapsto A X A^{*}$ preserva a hermiticidade, o determinante e o cone de luz futuro ($\operatorname{Tr}(A X A^{*}) > 0$ quando $X$ é positiva definida), definindo um homomorfismo sobrejetor 2 para 1 $\Phi \colon \mathrm{SL}(2, \mathbb{C}) \to \mathrm{SO}^{+}(1, 3)$ com $\ker\Phi = \{I, -I\}$.

## Álgebra de Lie de Lorentz e espinores (j_L, j_R) de dimensão finita

A álgebra de Lie real hexadimensional $\mathfrak{so}(1, 3)$ é gerada por três rotações $J_i$ e três boosts $K_i$ que obedecem $[J_i, J_j] = i\varepsilon_{ijk}J_k$, $[J_i, K_j] = i\varepsilon_{ijk}K_k$ e $[K_i, K_j] = -i\varepsilon_{ijk}J_k$. Formando as combinações complexas $N_i^{\pm} = \frac{1}{2}(J_i \pm i K_i)$ desacopla-se a álgebra complexificada em duas cópias comutantes de $\mathfrak{su}(2)$: $\mathfrak{so}(1, 3)_{\mathbb{C}} \cong \mathfrak{su}(2)_{\mathbb{C}} \oplus \mathfrak{su}(2)_{\mathbb{C}}$. Consequentemente, as representações irredutíveis de dimensão finita de $\mathrm{SL}(2, \mathbb{C})$ são rotuladas por pares $(j_L, j_R)$ de semi-inteiros com dimensão $(2j_L + 1)(2j_R + 1)$: espinores de Weyl canhotos $(1/2, 0)$, espinores de Weyl destros $(0, 1/2)$, quadrivetores $(1/2, 1/2)$ e tensores de campo eletromagnético $(1, 0) \oplus (0, 1)$.

## Definição

O **grupo de Lorentz** é $\mathrm{O}(1, 3) = \{\Lambda \in \mathrm{GL}(4, \mathbb{R}) : \Lambda^{T}\eta\Lambda = \eta\}$ com $\eta = \operatorname{diag}(1, -1, -1, -1)$. O **grupo de Lorentz restrito** é sua componente identidade $\mathrm{SO}^{+}(1, 3) = \{\Lambda \in \mathrm{O}(1, 3) : \det\Lambda = +1,\; \Lambda^0{}_0 \ge 1\}$. A **aplicação de recobrimento espinorial** $\Phi \colon \mathrm{SL}(2, \mathbb{C}) \to \mathrm{SO}^{+}(1, 3)$ é definida por
$$A(x^0 I + \mathbf{x}\cdot\boldsymbol{\sigma})A^{*} = \bigl((\Phi(A)x)^0 I + (\Phi(A)\mathbf{x})\cdot\boldsymbol{\sigma}\bigr).$$

## Teorema

**Teorema do recobrimento duplo SL(2, C).** A aplicação $\Phi \colon \mathrm{SL}(2, \mathbb{C}) \to \mathrm{SO}^{+}(1, 3)$ é um homomorfismo sobrejetor de grupos de Lie com núcleo $\{I, -I\} \cong \mathbb{Z}_2$. Como $\mathrm{SL}(2, \mathbb{C})$ é simplesmente conexo (a decomposição polar fornece $\mathrm{SL}(2, \mathbb{C}) \cong \mathrm{SU}(2) \times \mathbb{R}^3 \cong S^3 \times \mathbb{R}^3$), $\Phi$ é o recobrimento duplo universal e $\pi_1(\mathrm{SO}^{+}(1, 3)) \cong \mathbb{Z}_2$.

## Demonstração

Para $A \in \mathrm{SL}(2, \mathbb{C})$ e $X = X(x)$ Hermitiana, $(AXA^{*})^{*} = AX^{*}A^{*} = AXA^{*}$, logo $\Phi(A)$ é uma aplicação linear real em $\mathbb{R}^{1,3}$. Como $\det(AXA^{*}) = |\det A|^2 \det X = \det X$, temos $\Phi(A) \in \mathrm{O}(1, 3)$. Verificando o homomorfismo: $(AB)X(AB)^{*} = A(BXB^{*})A^{*}$, logo $\Phi(AB) = \Phi(A)\Phi(B)$. Além disso, a decomposição polar escreve toda $A \in \mathrm{SL}(2, \mathbb{C})$ de forma única como $A = U P$ com $U \in \mathrm{SU}(2)$ e $P = e^{H}$ Hermitiana positiva definida com $\operatorname{Tr}(H) = 0$ ($H \in \mathbb{R}^3$). Assim, $\mathrm{SL}(2, \mathbb{C}) \cong S^3 \times \mathbb{R}^3$ é conexo e simplesmente conexo, forçando $\Phi(\mathrm{SL}(2, \mathbb{C})) \subset \mathrm{SO}^{+}(1, 3)$.

Para encontrar $\ker\Phi$, suponha $A X A^{*} = X$ para toda $X$ Hermitiana. Tomando $X = I$ obtém-se $AA^{*} = I$, logo $A \in \mathrm{SU}(2)$ e $A^{*} = A^{-1}$. Então $A\sigma_i A^{-1} = \sigma_i$ para $i = 1, 2, 3$, forçando $A = \pm I$ como na demonstração de $\mathrm{SU}(2) \to \mathrm{SO}(3)$. Para a sobrejetividade, observe que $A \in \mathrm{SU}(2)$ gera todas as rotações espaciais $\mathrm{SO}(3)$, enquanto $A = \exp(\frac{\eta}{2}\sigma_3) = \operatorname{diag}(e^{\eta/2}, e^{-\eta/2})$ Hermitiana positiva envia $X = \operatorname{diag}(x^0+x^3, x^0-x^3)$ em $\operatorname{diag}(e^\eta(x^0+x^3), e^{-\eta}(x^0-x^3))$, que é um boost de Lorentz puro ao longo de $x^3$ com rapidez $\eta$:
<!-- verify: simultaneous boost equations share primed and unprimed components that the scalar sampler conflates -->
$$(x^0)' = x^0\cosh\eta + x^3\sinh\eta, \qquad (x^3)' = x^0\sinh\eta + x^3\cosh\eta.$$
Como todo $\Lambda \in \mathrm{SO}^{+}(1, 3)$ se fatora como $R_1 B_3(\eta) R_2$ com $R_1, R_2 \in \mathrm{SO}(3)$ (decomposição polar de Cartan), $\Phi$ é sobrejetora.

## Exemplo resolvido

Calcule a dimensão da representação irredutível de dimensão finita de $\mathrm{SL}(2, \mathbb{C})$ $(j_L, j_R) = (1, 1/2)$ (campo de Rarita-Schwinger quiral de spin 3/2) e verifique a matriz de boost $A = \operatorname{diag}(e^{\eta/2}, e^{-\eta/2})$ para $\cosh\eta = 5/3$, $\sinh\eta = 4/3$ (de modo que $e^{\eta} = 3$, $e^{\eta/2} = \sqrt{3}$).
Primeiro, $\dim(1, 1/2) = (2(1) + 1)(2(1/2) + 1) = 3 \times 2 = 6$. Segundo, aplicando $A = \operatorname{diag}(\sqrt{3}, 1/\sqrt{3})$ ao quadrivetor $x = (5, 0, 0, 3)$ obtém-se $X = \operatorname{diag}(8, 2)$ e $AXA^{*} = \operatorname{diag}(24, 2/3)$, logo $(x^0)' = \frac{1}{2}(24 + 2/3) = 37/3$ e $(x^3)' = \frac{1}{2}(24 - 2/3) = 35/3$. Verificando o intervalo invariante: $(37/3)^2 - (35/3)^2 = (1369 - 1225)/9 = 144/9 = 16 = 5^2 - 3^2$.

## Contraexemplo

Diferentemente do compacto $\mathrm{SU}(2)$, o grupo de Lorentz não compacto $\mathrm{SL}(2, \mathbb{C})$ **não admite representações unitárias de dimensão finita não triviais**! Suponha que $\rho \colon \mathrm{SL}(2, \mathbb{C}) \to \mathrm{U}(d)$ fosse uma representação unitária de dimensão finita não trivial. Como $K_3$ é não compacto e satisfaz $[J_1, K_2] = i K_3$ e $[K_1, K_2] = -i J_3$, a matriz de boost $e^{-i\eta K_3}$ em qualquer representação de dimensão finita como $(1/2, 0)$ é Hermitiana ($\operatorname{diag}(e^{\eta/2}, e^{-\eta/2})$), cujas entradas crescem exponencialmente quando $\eta \to \infty$ — impossível para uma matriz unitária cujos autovalores estão todos sobre a circunferência unitária! As representações unitárias de $\mathrm{SO}^{+}(1, 3)$ (e do grupo de Poincaré) em espaços de Hilbert quânticos devem, portanto, ser **de dimensão infinita**.

### Erro comum

Os estudantes frequentemente confundem os espinores de Weyl $(1/2, 0)$ e $(0, 1/2)$ com representações unitárias do grupo de Lorentz ou pensam que espinores de Lorentz de dimensão finita descrevem diretamente estados de Hilbert de uma partícula. As representações de dimensão finita de $\mathrm{SL}(2, \mathbb{C})$ atuam sobre *componentes de campo* clássicos/quânticos $\psi_\alpha(x)$ em um ponto; a representação unitária atua sobre o espaço de Hilbert de dimensão infinita das funções de onda $\psi(x) \mapsto S(\Lambda)\psi(\Lambda^{-1}x)$!

## Conceitos relacionados

Esta aula se baseia em Recobrimento duplo SU(2) de SO(3) e representações espinoriais e em Relatividade especial e transformações de Lorentz. Ela fornece a base para Álgebras de Clifford e representações de matrizes gama e Grupo de Poincaré, invariantes de Casimir e álgebra de Lie.
