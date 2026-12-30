# Ondas estacionárias e harmônicos de contorno

Confinar uma onda entre fronteiras refletoras converte um contínuo de modos viajantes em uma escada discreta de frequências ressonantes. Cordas de violão dedilhadas, tubos de órgão e cavidades laser Fabry-Perot exibem todos nós estacionários de deslocamento permanentemente nulo e ventres de oscilação máxima. As ondas estacionárias fornecem o análogo clássico direto da quantização de energia em poços quânticos, onde as condições de contorno sobre a função de onda selecionam modos de de Broglie estacionários discretos.

## Interferência de ondas contrapropagantes

Superpor duas ondas contrapropagantes idênticas produz $y(x,t) = 2A\sin(kx)\cos(\omega t)$. Nós adjacentes estão separados por $\lambda/2$. Todos os pontos entre nós consecutivos oscilam em fase com fluxo de energia médio no tempo nulo.

## Harmônicos de corda com extremidades fixas

Uma corda de comprimento $L$ presa em $x = 0$ e $x = L$ obedece a $y(0,t) = y(L,t) = 0$. Isso fixa $k_n = n\pi/L$ ($n = 1, 2, 3, \dots$), dando $\lambda_n = 2L/n$ e $f_n = n v/(2L) = n f_1$. O modo $n$ tem $n$ meios comprimentos de onda e $n - 1$ nós internos.

## Ressonâncias de tubo aberto-fechado

Um tubo acústico fechado em $x = 0$ (nó) e aberto em $x = L$ (ventre) impõe $\sin(kL) = \pm 1$. Apenas quartos de comprimento de onda ímpares se ajustam: $L = (2m - 1)\lambda/4$ ($m = 1, 2, 3, \dots$), dando $f_m = (2m - 1)v/(4L)$ com todos os harmônicos pares ausentes.

## Definição

Em $x \in [0, L]$ ($L > 0$, unidade $\mathrm{m}$) com velocidade de onda $v > 0$ ($\mathrm{m/s}$, dimensão $L T^{-1}$), um modo normal é $y_n(x,t) = X_n(x)\cos(\omega_n t + \phi_n)$ resolvendo $\partial^2 y/\partial t^2 = v^2 \partial^2 y/\partial x^2$. Para extremidades fixas $X_n(0) = X_n(L) = 0$, $X_n(x) = A_n\sin(k_n x)$ com $k_n = n\pi/L$ ($\mathrm{rad/m}$), $\lambda_n = 2L/n$ ($\mathrm{m}$) e $f_n = nv/(2L)$ ($\mathrm{Hz}$). Para extremidades fechada-aberta $X_m(0) = X_m'(L) = 0$, $k_m = (2m - 1)\pi/(2L)$ e $f_m = (2m - 1)v/(4L)$.

## Dedução

Substitua $y(x,t) = X(x)T(t)$ em $\partial^2 y/\partial t^2 = v^2 \partial^2 y/\partial x^2$ e divida por $v^2 X(x)T(t)$:
$$\frac{1}{v^2}\frac{T''(t)}{T(t)} = \frac{X''(x)}{X(x)} = -k^2.$$
A oscilação limitada exige $k^2 > 0$, dando $X(x) = C\sin(kx) + D\cos(kx)$ e $\omega = vk$. Impor $X(0) = 0$ fixa $D = 0$. Fixar $X(L) = 0$ com $C \neq 0$ força $\sin(kL) = 0$, então $kL = n\pi$ ($n \in \mathbb{Z}^+$), logo $\lambda_n = 2L/n$ e $f_n = nv/(2L)$. Para uma extremidade aberta livre em $x = L$, $X'(L) = Ck\cos(kL) = 0$ seleciona $kL = (2m - 1)\pi/2$.

## Exemplo resolvido

Uma corda de violino de comprimento $L = 0,60\,\mathrm{m}$ tem velocidade de onda $v = 240\,\mathrm{m/s}$. Encontre $f_1$, $f_4$ e o espaçamento entre nós no modo $n = 4$.

1. Fundamental: $f_1 = v/(2L) = 240/(2 \times 0,60) = 200\,\mathrm{Hz}$. Verificação de unidade: $(\mathrm{m/s})/\mathrm{m} = \mathrm{s^{-1}} = \mathrm{Hz}$.
2. Quarto harmônico: $f_4 = 4 f_1 = 800\,\mathrm{Hz}$.
3. Espaçamento entre nós: $\Delta x_{\text{nó}} = \lambda_4/2 = L/4 = 0,60/4 = 0,15\,\mathrm{m}$.

## Casos limites e validade

Quando $L \to \infty$, o espaçamento entre modos adjacentes $\Delta f = v/(2L) \to 0$ funde-se no espectro contínuo de ondas viajantes. Tubos reais de raio $r$ exigem uma correção de extremidade acústica $\sim 0,6 r$ nas bocas abertas, então as fórmulas ideais valem quando $r \ll L$. A rigidez finita do fio adiciona um termo de flexão de quarta ordem que desloca ligeiramente os harmônicos superiores para cima.

### Erro comum

Os estudantes frequentemente definem o comprimento de onda fundamental de uma corda fixa como $L$ em vez de $2L$, esquecendo que um meio comprimento de onda entre nós adjacentes corresponde a metade de um comprimento de onda. Incluir harmônicos pares em um tubo semiaberto também viola a condição de ventre na extremidade aberta.

## Conceitos relacionados

Esta lição se baseia em Ondas viajantes e a equação de onda linear e Expansões em autofunções. Ela leva diretamente a Poço quadrado infinito e energias quantizadas.
