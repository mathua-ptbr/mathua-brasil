# Formas de Chern-Simons, monopólos e invariantes topológicos

Invariantes topológicos na teoria de gauge são números discretos — inteiros quantizados por grupos de homotopia e classes características — que não podem mudar sob nenhuma deformação contínua suave dos campos de gauge. Três construções marcantes exibem essa quantização em diversas dimensões: em 2D e 3D, os **monopólos magnéticos de Dirac e de 't Hooft-Polyakov** quantizam a carga magnética via o primeiro número de Chern $c_1 \in \mathbb{Z}$ e $\pi_2(G/H)$; em 3D, a **forma tridimensional de Chern-Simons** $\omega_{\mathrm{CS}}$ serve como a primitiva local cuja derivada exterior é a densidade de Pontryagin 4D $\operatorname{Tr}(F \wedge F)$ e cujo deslocamento de gauge força a quantização do nível de Chern-Simons $k \in \mathbb{Z}$! Essas cargas topológicas governam o efeito Hall quântico, os theta-vácuos da QCD e a teoria quântica de campos topológica.

## A forma tridimensional de Chern-Simons e a quantização do nível

Sobre um fibrado principal $\mathrm{SU}(N)$ trivializado sobre uma 3-variedade $M^3$ (ou uma carta de $\mathbb{R}^4$), defina a **forma tridimensional de Chern-Simons**
$$\omega_{\mathrm{CS}}(A) = \operatorname{Tr}\!\left(A \wedge dA + \frac{2}{3}A \wedge A \wedge A\right).$$
Sua derivada exterior reproduz identicamente a densidade de instanton 4D: $d\omega_{\mathrm{CS}}(A) = \operatorname{Tr}(F \wedge F)$! Consequentemente, pelo teorema de Stokes sobre um cilindro 4D $[t_1, t_2] \times S^3$, o número de instanton $k \in \mathbb{Z}$ é igual à **diferença dos números de enrolamento de Chern-Simons** $n_{\mathrm{CS}}(t_2) - n_{\mathrm{CS}}(t_1)$ entre os estados de vácuo inicial e final! Crucialmente, sob uma **transformação de gauge grande** $g \colon S^3 \to \mathrm{SU}(2)$ de grau de enrolamento $m \in \pi_3(\mathrm{SU}(2)) \cong \mathbb{Z}$, a integral de Chern-Simons se desloca por $8\pi^2 m$! Portanto, para que o peso da integral de caminho quântica $\exp(i S_{\mathrm{CS}}[A]) = \exp\!\left(\frac{ik}{4\pi}\int_{M^3}\omega_{\mathrm{CS}}\right)$ permaneça invariante de gauge ($e^{2\pi i k m} = 1$), o **nível de Chern-Simons $k$ deve ser um número inteiro**!

## Quantização de Dirac e o primeiro número de Chern

Um monopólo magnético pontual de carga magnética $g_m$ na origem de $\mathbb{R}^3$ cria campo magnético $\mathbf{B} = \frac{g_m}{4\pi r^2}\hat{\mathbf{r}}$ com fluxo total $\Phi_B = \int_{S^2} F = g_m$. Como $\int_{S^2} F \neq 0$, o teorema de Stokes proíbe um único potencial vetor suave $\mathbf{A}$ em toda a $S^2$: são necessárias cartas norte e sul $\mathbf{A}_N, \mathbf{A}_S$ coladas no equador $S^1$ por uma função de transição $\mathrm{U}(1)$ $g_{NS}(\phi) = e^{i e g_m \phi / (2\pi\hbar)}$. A univalência de $g_{NS}$ em torno de $\phi \in [0, 2\pi]$ força a **condição de quantização de Dirac** (em unidades $\hbar = c = 1$):
$$\frac{e g_m}{2\pi} = n \in \mathbb{Z} \iff e g_m = 2\pi n,$$
onde $n = \frac{e}{2\pi}\int_{S^2} F = \int_{S^2} c_1(P) \in \mathbb{Z}$ é literalmente o **primeiro número de Chern** do fibrado principal $\mathrm{U}(1)$ sobre $S^2$ (o fibrado de Hopf para $n = 1$)!

## Monopólos de 't Hooft-Polyakov e a cota de Bogomolny-Prasad-Sommerfield

Enquanto um monopólo de Dirac tem um núcleo singular em $r = 0$, quebrar espontaneamente um grupo de gauge compacto simplesmente conexo $G = \mathrm{SU}(2)$ até $H = \mathrm{U}(1)$ por meio de um campo de Higgs adjunto $\Phi$ ($|\Phi| \to v > 0$ no infinito espacial) produz **monopólos magnéticos de 't Hooft-Polyakov** suaves, de energia finita, classificados por $\pi_2(\mathrm{SU}(2)/\mathrm{U}(1)) = \pi_2(S^2) \cong \mathbb{Z}$! Completar o quadrado no funcional de energia estática 3D $E = \int_{\mathbb{R}^3}\left(\frac{1}{2g^2}|B_i^a|^2 + \frac{1}{2}|D_i\Phi^a|^2 + V(\Phi)\right)d^3 x$ produz a **cota de energia BPS** $E \ge \frac{4\pi v |m|}{g}$, saturada pelas equações de Bogomolny de primeira ordem $B_i = \pm D_i\Phi$ quando $V \equiv 0$!

## Definição

Para uma conexão de gauge $A$ com valores em $\mathfrak{su}(N)$ (anti-hermitiana, $\operatorname{Tr}(T_a T_b) = -\frac{1}{2}\delta_{ab}$), a **forma tridimensional de Chern-Simons** é $\omega_{\mathrm{CS}}(A) = \operatorname{Tr}(A \wedge dA + \frac{2}{3}A \wedge A \wedge A)$; a **ação de Chern-Simons** no nível $k$ sobre uma 3-variedade fechada orientada $M^3$ é
$$S_{\mathrm{CS}}[A] = -\frac{k}{4\pi}\int_{M^3} \operatorname{Tr}\!\left(A \wedge dA + \frac{2}{3}A \wedge A \wedge A\right).$$
Para um campo de gauge $\mathrm{U}(1)$ $F = dA$ sobre uma 2-variedade fechada orientada $\Sigma$ (carga elétrica $e = 1$), o **primeiro número de Chern** é $c_1 = \frac{1}{2\pi}\int_\Sigma F \in \mathbb{Z}$.

## Teorema

**Identidade de transgressão, deslocamento de gauge de Chern-Simons e cota de monopólo BPS.**
1. $d\omega_{\mathrm{CS}}(A) = \operatorname{Tr}(F \wedge F)$ identicamente para toda conexão $A$.
2. Sob uma transformação de gauge suave $A' = g^{-1}Ag + g^{-1}dg$ sobre uma 3-variedade fechada $M^3$,
$$\int_{M^3} \omega_{\mathrm{CS}}(A') - \int_{M^3} \omega_{\mathrm{CS}}(A) = -\frac{1}{3}\int_{M^3} \operatorname{Tr}\!\bigl((g^{-1}dg)^3\bigr) = 8\pi^2 \deg(g), \qquad \deg(g) \in \mathbb{Z}.$$
3. Para um monopólo de Yang-Mills-Higgs $\mathrm{SU}(2)$ 3D suave de energia finita com norma de vácuo de Higgs $v > 0$, acoplamento $g > 0$, potencial $V(\Phi) \ge 0$ e número de enrolamento inteiro $m \in \pi_2(S^2) \cong \mathbb{Z}$, a energia estática satisfaz $E \ge \frac{4\pi v |m|}{g}$.

## Demonstração

Para (1), derive $\omega_{\mathrm{CS}}(A) = \operatorname{Tr}(A \wedge dA + \frac{2}{3}A^3)$ usando a regra de Leibniz graduada ($dA$ tem grau 2, $A$ tem grau 1):
$$d\omega_{\mathrm{CS}}(A) = \operatorname{Tr}\!\left(dA \wedge dA + \frac{2}{3}(dA \wedge A \wedge A - A \wedge dA \wedge A + A \wedge A \wedge dA)\right).$$
Pela ciclicidade do traço sobre formas com valores matriciais ($\operatorname{Tr}(\alpha \wedge \beta) = (-1)^{pq}\operatorname{Tr}(\beta \wedge \alpha)$): mover a 1-forma $A$ além da 3-forma $dA \wedge A$ acarreta $(-1)^{1\cdot 3} = -1$, de modo que $-\operatorname{Tr}(A \wedge dA \wedge A) = +\operatorname{Tr}(dA \wedge A \wedge A)$; analogamente $\operatorname{Tr}(A \wedge A \wedge dA) = \operatorname{Tr}(dA \wedge A \wedge A)$! Logo os três termos cúbicos somam $\frac{2}{3}\cdot 3 = 2\operatorname{Tr}(dA \wedge A^2)$. Enquanto isso, $\operatorname{Tr}(A^4) = 0$ porque mover um $A$ ciclicamente além de $A^3$ dá $\operatorname{Tr}(A \wedge A^3) = -\operatorname{Tr}(A^3 \wedge A) = -\operatorname{Tr}(A^4)$! Portanto
$$d\omega_{\mathrm{CS}}(A) = \operatorname{Tr}(dA \wedge dA + 2\,dA \wedge A^2 + A^4) = \operatorname{Tr}\bigl((dA + A^2)\wedge(dA + A^2)\bigr) = \operatorname{Tr}(F \wedge F).$$

Para (2), substitua $A' = g^{-1}Ag + \theta$ onde $\theta = g^{-1}dg$ obedece à equação de Maurer-Cartan $d\theta = -\theta \wedge \theta$. Álgebra direta fornece
$$\omega_{\mathrm{CS}}(A') = \omega_{\mathrm{CS}}(A) - d\operatorname{Tr}(dg\,g^{-1} \wedge A) - \frac{1}{3}\operatorname{Tr}(\theta^3).$$
Integrar sobre $M^3$ fechada descarta o termo exato pelo teorema de Stokes, restando $-\frac{1}{3}\int_{M^3}\operatorname{Tr}((g^{-1}dg)^3) = 8\pi^2 \deg(g)$ onde $\deg(g) \in \mathbb{Z}$ é o grau de aplicação de $g \colon M^3 \to \mathrm{SU}(2) \cong S^3$ (normalizado por $\operatorname{Vol}(S^3) = 2\pi^2$ e $\operatorname{Tr}(T_a T_b) = -\frac{1}{2}\delta_{ab}$).

Para (3), complete o quadrado em $E$ usando $V(\Phi) \ge 0$:
$$E \ge \frac{1}{2}\int_{\mathbb{R}^3}\left|\frac{1}{g}B_i^a \mp D_i\Phi^a\right|^2 d^3 x \pm \frac{1}{g}\int_{\mathbb{R}^3} B_i^a D_i\Phi^a\,d^3 x \ge \frac{1}{g}\left|\int_{\mathbb{R}^3} \partial_i(B_i^a \Phi^a)\,d^3 x\right|,$$
onde usamos a identidade de Bianchi $D_i B_i^a = 0$ para reescrever $B_i^a D_i\Phi^a = \partial_i(B_i^a \Phi^a)$. Pelo teorema de Gauss em $S^2_\infty$, $\int_{S^2_\infty} \Phi^a B_i^a dS_i = v \cdot \frac{4\pi m}{g} \cdot g = 4\pi v m$ (correspondendo à carga magnética $g_m = 4\pi m/g$), resultando em $E \ge \frac{4\pi v |m|}{g}$!

## Exemplo resolvido

Calcule três invariantes topológicos concretamente:
1. **Monopólo de Dirac**: Um monopólo magnético de carga topológica $n = 3$ interagindo com carga elétrica $e = 2$ (unidades $\hbar = c = 1$) deve carregar carga magnética $g_m = \frac{2\pi n}{e} = \frac{6\pi}{2} = 3\pi$.
2. **Deslocamento de Chern-Simons**: Sob uma transformação de gauge grande $\mathrm{SU}(2)$ de grau de enrolamento $m = 4$ sobre $S^3$ no nível $k = 5$, a ação de Chern-Simons $S_{\mathrm{CS}}$ se desloca por $2\pi k m = 2\pi(5)(4) = 40\pi$, deixando $e^{iS_{\mathrm{CS}}}$ estritamente invariante ($e^{40\pi i} = 1$).
3. **Massa do monopólo BPS**: Para um monopólo BPS $\mathrm{SU}(2) \to \mathrm{U}(1)$ com valor esperado de vácuo do Higgs $v = 10$, acoplamento de gauge $g = 2$ e enrolamento topológico $m = 3$, a massa BPS exata é
$$M_{\mathrm{BPS}} = \frac{4\pi v |m|}{g} = \frac{4\pi (10)(3)}{2} = 60\pi \approx 188,50.$$

## Contraexemplo

Para uma teoria de Chern-Simons **abeliana** $\mathrm{U}(1)$ sobre $S^3$, como $\pi_3(\mathrm{U}(1)) = 0$ NÃO tem transformações de gauge grandes de grau não nulo, o nível $k$ NÃO é quantizado apenas sobre $S^3$ (ele se torna quantizado somente em variedades com $H^1$ ou $H^2$ não triviais, como $T^3$ ou via entrelaçamento do efeito Hall quântico fracionário!). Por outro lado, em uma teoria não abeliana $\mathrm{SU}(2)$ com nível **não inteiro** $k = 1/2$, uma transformação de gauge grande de grau 1 altera o peso da integral de caminho por $e^{2\pi i (1/2)} = -1$, tornando a função de partição quântica **inconsistente** (uma anomalia de gauge global)! De modo semelhante, quebrar $\mathrm{SU}(2)$ completamente até $H = \{e\}$ dá $\pi_2(\mathrm{SU}(2)) = 0$, de modo que **não existem monopólos topológicos suaves** sem um subgrupo $\mathrm{U}(1)$ não quebrado!

### Erro comum

Estudantes frequentemente confundem a **corda de Dirac** (a linha de singularidade de coordenadas que vai de um monopólo de Dirac até o infinito dentro de uma única carta) com um solenoide fisicamente observável. Como $\mathbf{A}_N - \mathbf{A}_S = \nabla(g_m \phi / 2\pi)$ é uma transformação de gauge pura sempre que $e g_m = 2\pi n$, a corda de Dirac pode ser movida arbitrariamente por uma transformação de gauge e carrega fase de Aharonov-Bohm física nula ($e^{i e g_m} = e^{2\pi i n} = 1$)!

## Conceitos relacionados

Esta aula se baseia em Campos de Yang-Mills autoduais e instantons BPST e Introdução às classes características. Ela conecta a geometria diferencial com fases topológicas da matéria, influxo de anomalias e teoria quântica de campos.
