# Aproximação semiclássica WKB e quantização

Quando um potencial $V(x)$ varia lentamente ao longo de um comprimento de onda local de de Broglie $\lambda(x) = h/p(x)$ ($|\mathrm{d}\lambda/\mathrm{d}x| \ll 1$), a aproximação de Wentzel-Kramers-Brillouin (WKB) produz funções de onda analíticas precisas, energias ligadas quantizadas e taxas de tunelamento por barreira suave. O casamento das ondas oscilatórias da região permitida com as caudas evanescentes da região proibida através dos pontos de retorno de Airy fornece a quantização de Bohr-Sommerfeld (com deslocamentos de fase de Maslov) e a lei exponencial de tunelamento de George Gamow para o decaimento alfa nuclear e a emissão de campo.

## Comprimento de onda local e escala de amplitude WKB

Em uma região classicamente permitida ($E > V$) com momento local $p(x) = \sqrt{2m(E - V(x))}$, as ondas WKB são $\psi(x) \approx [C/\sqrt{p(x)}]\exp(\pm\frac{i}{\hbar}\int p(x)\,\mathrm{d}x)$. A densidade de probabilidade $|\psi|^2 \propto 1/p(x)$ corresponde ao tempo de permanência clássico: as partículas demoram mais onde se movem mais devagar.

## Quantização WKB de Bohr-Sommerfeld com fases de Maslov

A conexão através de dois pontos de retorno suaves $x_1, x_2$ adiciona $\pi/4$ de fase por ponto de retorno, fixando $\int_{x_1}^{x_2} p(x)\,\mathrm{d}x = (n + \frac{1}{2})\pi\hbar$ ($n = 0, 1, 2, \dots$). Uma parede rígida mais um ponto de retorno suave dá $(n + \frac{3}{4})\pi\hbar$; duas paredes rígidas dão $(n + 1)\pi\hbar$.

## Tunelamento WKB através de barreiras suaves (fator de Gamow)

Através de uma barreira suave $V(x) > E$ em $[x_1, x_2]$ com $\kappa(x) = \sqrt{2m(V(x) - E)}/\hbar$, a transmissão WKB obedece $T_{\text{WKB}} \approx \exp(-2\gamma)$ onde $\gamma = \int_{x_1}^{x_2}\kappa(x)\,\mathrm{d}x$. Isso explica as meias-vidas do decaimento alfa nuclear abrangendo 24 ordens de magnitude.

## Definição

Com $p(x) = \sqrt{2m(E - V(x))}$ ($\mathrm{kg\cdot m/s}$) para $E > V$ e $\kappa(x) = \sqrt{2m(V(x) - E)}/\hbar$ ($\mathrm{m^{-1}}$) para $E < V$, sob $|\hbar p'(x)|/p(x)^2 \ll 1$:
$$\int_{x_1}^{x_2} p(x)\,\mathrm{d}x = \left(n + \frac{\mu}{4}\right)\pi\hbar \quad (n \in \mathbb{Z}_{\ge 0}), \qquad T_{\text{WKB}} = e^{-2\gamma}, \qquad \gamma = \int_{x_1}^{x_2}\kappa(x)\,\mathrm{d}x,$$
onde o índice de Maslov $\mu = 2$ (dois pontos de retorno suaves), $\mu = 3$ (uma parede rígida, um ponto suave) e $\mu = 4$ (duas paredes rígidas).

## Dedução

Substituindo $\psi = A e^{i\phi}$ em $\psi'' + (p/\hbar)^2\psi = 0$ obtém-se a parte imaginária exata $(A^2\phi')' = 0 \implies A = C/\sqrt{|\phi'|}$ e a parte real $A'' - A(\phi')^2 + (p/\hbar)^2 A = 0$. Desprezando o termo pequeno $A''/A$ obtém-se $\phi' = \pm p/\hbar$ e $\psi \approx C p^{-1/2}e^{\pm(i/\hbar)\int p\,\mathrm{d}x}$. Linearizar $V$ em cada ponto de retorno suave casa com a assintótica de Airy com deslocamento de fase de $\pi/4$ por extremidade, resultando em $\int_{x_1}^{x_2} p\,\mathrm{d}x = (n + \frac{1}{2})\pi\hbar$.

## Exemplo resolvido

Encontre as energias WKB $E_n$ para o poço linear simétrico $V(x) = F|x|$ ($F > 0$; pontos de retorno $\pm E/F$) e calcule $E_2$ quando $[9\pi^2\hbar^2 F^2/(32m)]^{1/3} = 1,00\,\mathrm{eV}$.

1. Integral de ação:
$$\int_{-E/F}^{E/F}\sqrt{2m(E - F|x|)}\,\mathrm{d}x = 2\sqrt{2m}\cdot\frac{2}{3F}E^{3/2} = \frac{4\sqrt{2m}}{3F}E^{3/2}.$$
Verificação de unidades: $\mathrm{kg^{1/2}\cdot J^{3/2}/(J/m)} = \mathrm{J\cdot s}$ (ação).
2. Igualando a $(n + \frac{1}{2})\pi\hbar$: $E_n = \left(\frac{9\pi^2\hbar^2 F^2}{32m}\right)^{1/3}(n + \frac{1}{2})^{2/3}$.
3. Em $n = 2$: $E_2 = (2,5)^{2/3} \approx 1,84\,\mathrm{eV}$.

## Casos limites e validade

A WKB reproduz o espectro EXATO tanto para o poço quadrado infinito quanto para o oscilador harmônico. Para potenciais gerais, a WKB torna-se assintoticamente exata à medida que $n \to \infty$ ($\hbar \to 0$). A fórmula de tunelamento $e^{-2\gamma}$ exige barreiras opacas ($\gamma \gg 1$); exatamente no pico de uma barreira parabólica ($\gamma = 0$), a transmissão exata é $\frac{1}{2}$ em vez de 1.

### Erro comum

Os estudantes frequentemente aplicam $(n + \frac{1}{2})\pi\hbar$ a um poço gravitacional quicante acima de um piso rígido ($V(z) = mgz$ para $z > 0$, $\infty$ para $z \le 0$). Uma parede rígida mais um ponto de retorno suave desloca o offset de quantização para $n + \frac{3}{4}$.

## Conceitos relacionados

Esta aula se baseia em Barreiras de potencial e tunelamento quântico e A aproximação WKB.
