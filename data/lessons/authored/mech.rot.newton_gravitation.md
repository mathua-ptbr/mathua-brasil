# Gravitação newtoniana e a lei de Gauss para a gravitação

Newton unificou a queda terrestre das maçãs e as órbitas planetárias celestes com uma única lei do inverso do quadrado: cada par de massas se atrai ao longo da linha que as une com uma força proporcional ao produto de suas massas e inversamente proporcional ao quadrado de sua separação. Para planetas extensos, estrelas e halos galácticos, a lei de Gauss para a gravitação transforma o teorema da divergência em um atalho sem esforço — provando o teorema das cascas de Newton em três linhas e calculando campos gravitacionais tanto fora quanto no interior profundo de distribuições esféricas de massa.

## Definição

A força gravitacional exercida pela massa pontual $M > 0$ na origem sobre a massa pontual $m > 0$ na posição $\mathbf{r}$ ($r = \|\mathbf{r}\| > 0$, $\text{m}$) é
$$\mathbf{F}_g = -\frac{GMm}{r^2}\hat{\mathbf{r}} = m\mathbf{g}(\mathbf{r}),$$
onde $G \approx 6,674 \times 10^{-11}\text{ N}\cdot\text{m}^2/\text{kg}^2$ ($[M]^{-1}[L]^3[T]^{-2}$) é a constante gravitacional de Newton e $\mathbf{g}(\mathbf{r})$ ($\text{m/s}^2 = \text{N/kg}$) é o campo gravitacional. A energia potencial gravitacional (que se anula quando $r \to \infty$) é $U(r) = -GMm/r$ ($\text{J}$), e o potencial gravitacional é $\Phi(r) = U/m = -GM/r$ ($\text{J/kg}$).

## Campo e potencial gravitacionais do inverso do quadrado

Para uma massa pontual ou fora de um corpo com simetria esférica de massa $M$, o módulo do campo decai como $g(r) = GM/r^2 = g_0 (R/r)^2$, onde $g_0 = GM/R^2$ é a gravidade na superfície de raio $R$. Dobrar a distância ao centro do planeta reduz a gravidade a um quarto. A superposição soma $\mathbf{g}$ vetorialmente e $\Phi$ escalarmente entre múltiplas massas.

## Lei de Gauss para a gravitação e o teorema das cascas de Newton

Para qualquer superfície gaussiana fechada $S$ que encerra uma massa total $M_{\text{enc}}$, o fluxo gravitacional obedece
$$\oint_S \mathbf{g}\cdot d\mathbf{A} = -4\pi G M_{\text{enc}}.$$
Por simetria esférica, uma casca esférica uniforme exerce campo gravitacional nulo em todos os pontos no interior de sua cavidade oca ($M_{\text{enc}} = 0$) e age externamente exatamente como se toda a sua massa estivesse concentrada no centro. No interior de uma esfera maciça uniforme de massa $M$ e raio $R$, $M_{\text{enc}}(r) = M(r/R)^3$, de modo que a gravidade cresce linearmente com o raio:
$$g(r) = \frac{GM}{R^3}r = g_0\frac{r}{R} \quad (0 \le r \le R).$$

## Velocidade de escape e energia de ligação gravitacional

Para escapar do raio $r$ até $r \to \infty$ com velocidade final nula ($E = K + U = 0$), um projétil precisa da velocidade de escape
$$v_{\text{esc}} = \sqrt{\frac{2GM}{r}} = \sqrt{2 g(r) r},$$
que é $\sqrt{2}$ vezes a velocidade orbital circular no mesmo raio e é estritamente independente da massa $m$ do projétil.

## Dedução

Considere uma massa pontual $M$ no centro de uma esfera de raio $r$. O campo radialmente para dentro $\mathbf{g} = -(GM/r^2)\hat{\mathbf{r}}$ tem módulo constante sobre a área $4\pi r^2$, logo $\oint \mathbf{g}\cdot d\mathbf{A} = (-GM/r^2)(4\pi r^2) = -4\pi G M$, independente de $r$. Por superposição e pelo teorema da divergência, $\nabla\cdot\mathbf{g} = -4\pi G\rho$ localmente e $\oint_S \mathbf{g}\cdot d\mathbf{A} = -4\pi G M_{\text{enc}}$ globalmente. No interior de uma esfera uniforme de densidade $\rho = 3M/(4\pi R^3)$ em $r < R$, $M_{\text{enc}} = \frac{4}{3}\pi r^3\rho = M(r/R)^3$, logo $-g(r)(4\pi r^2) = -4\pi G M r^3/R^3 \implies g(r) = GMr/R^3$.

## Exemplo resolvido

Um planeta esférico uniforme tem raio $R = 4000\text{ km} = 4 \times 10^6\text{ m}$ e gravidade na superfície $g_0 = 9\text{ m/s}^2$. Determine: (1) o campo gravitacional a uma profundidade $R/3$ abaixo da superfície (isto é, em $r = 2R/3$); (2) o campo a uma altitude $h = 2R$ acima da superfície ($r = 3R$); e (3) a velocidade de escape na superfície $v_{\text{esc}}$.

No interior da esfera uniforme ($r = 2R/3$), $g(2R/3) = g_0(2/3) = 9(2/3) = 6\text{ m/s}^2$. Fora, em $r = 3R$, $g(3R) = g_0(R/(3R))^2 = 9 / 9 = 1\text{ m/s}^2$. Para a velocidade de escape na superfície,
$$v_{\text{esc}} = \sqrt{2 g_0 R} = \sqrt{2(9\text{ m/s}^2)(4 \times 10^6\text{ m})} = \sqrt{72 \times 10^6} = 6000\sqrt{2} \approx 8485,28\text{ m/s}.$$
Verificação dimensional: $\sqrt{(\text{m/s}^2)(\text{m})} = \text{m/s}$.

## Casos limites e validade

No centro do planeta ($r = 0$), $g(0) = 0$ por simetria, embora o potencial gravitacional $\Phi(0) = -\frac{3}{2}GM/R$ esteja em seu mínimo negativo mais profundo. Quando $r \to \infty$, $g(r) \to 0$ e $U(r) \to 0$. A gravitação newtoniana falha em campos gravitacionais intensos, onde $2GM/(rc^2)$ não é pequeno (buracos negros, precessão do periélio de Mercúrio, lentes gravitacionais), situações em que a relatividade geral de Einstein é necessária.

### Erro comum

Os estudantes frequentemente substituem a altitude $h$ acima da superfície diretamente em $g = GM/h^2$ em vez da distância ao centro do planeta $r = R + h$, ou usam $U = mgh$ para naves espaciais que se afastam milhares de quilômetros de um planeta. Meça sempre $r$ a partir do centro e use $U = -GMm/r$ sempre que $h$ for comparável a $R$.

## Conceitos relacionados

Esta aula se baseia em Forças conservativas e energia potencial e no Teorema da divergência. Ela prepara o terreno para Redução de força central e potencial efetivo e Leis de Kepler e mecânica orbital.
