# Modelo de Ising e transições de fase em campo médio

Partículas sem interação nunca sofrem uma transição de fase ferromagnética por conta própria; o alinhamento espontâneo exige interação cooperativa entre vizinhos. O **modelo de Ising** reduz o ferromagnetismo à sua essência matemática: spins clássicos $s_i = \pm 1$ em uma rede com acoplamento entre vizinhos mais próximos $J > 0$. Substituir os vizinhos flutuantes de cada spin por sua magnetização média $m = \langle s_i \rangle$ produz a **teoria de campo médio**, que prevê uma transição de fase contínua em $T_c = zJ/k_B$, quebra espontânea de simetria abaixo de $T_c$ e divergência da suscetibilidade de Curie-Weiss acima de $T_c$.

## Hamiltoniana de spin de Ising e energia de troca do estado fundamental

Em uma rede de $N$ sítios, cada um com $z$ vizinhos mais próximos, a hamiltoniana de Ising em campo externo $h$ (em unidades de energia, $h = \mu_B B$) é
$$H = -J \sum_{\langle i,j \rangle} s_i s_j - h \sum_{i=1}^N s_i, \qquad s_i \in \{-1, +1\}.$$
No estado fundamental ferromagnético ($J > 0$, todos os $s_i = +1$), a energia total é $E_0 = -\frac{1}{2}zNJ - Nh$ e inverter um spin interior custa $\Delta E = 2zJ + 2h$.

## Temperatura crítica de campo médio T_c = z J / k_B

Substituir a soma dos spins vizinhos $\sum_{j \in \text{nn}(i)} s_j$ por $z m$ cria um campo efetivo $h_{\text{eff}} = z J m + h$, produzindo a **equação de autoconsistência de campo médio**:
$$m = \tanh\!\left[\beta(z J m + h)\right].$$
Em $h = 0$, uma magnetização espontânea não nula $m \neq 0$ surge precisamente quando a inclinação na origem excede 1: $\beta z J > 1$, fixando a **temperatura crítica de campo médio**
$$T_c = \frac{z J}{k_B}.$$

## Suscetibilidade paramagnética de Curie-Weiss e parâmetro de ordem

Para $T > T_c$ e $h$ pequeno, linearizar $m \approx \beta(zJm + h)$ fornece a **lei de Curie-Weiss**:
$$\chi = \left.\frac{\partial m}{\partial h}\right|_{h=0} = \frac{1}{k_B(T - T_c)} \propto (T - T_c)^{-\gamma}, \qquad \gamma = 1.$$
Logo abaixo de $T_c$ com $h = 0$, expandir $\tanh(x) \approx x - \frac{1}{3}x^3$ fornece
$$m \approx \sqrt{3\left(1 - \frac{T}{T_c}\right)} \propto (T_c - T)^{\beta}, \qquad \beta = \frac{1}{2}.$$

## Definição

O **acoplamento de troca** $J$ e a **energia de campo magnético** $h$ têm unidade SI $\text{J}$; o **número de coordenação** $z$, o **parâmetro de ordem** $m = \langle s_i \rangle \in [-1, 1]$ e os expoentes críticos $\beta, \gamma$ são adimensionais; $T_c = zJ/k_B$ tem unidade $\text{K}$ e $\chi = \partial m/\partial h$ tem unidade $\text{J}^{-1}$.

## Dedução

Escreva cada spin como $s_i = m + \delta s_i$ e descarte o termo quadrático de flutuação $\delta s_i \delta s_j$ em $s_i s_j \approx m(s_i + s_j) - m^2$. Substituindo em $H$, a rede se desacopla em $N$ spins independentes em campo efetivo $h_{\text{eff}} = zJm + h$:
$$H_{\text{MF}} = \frac{1}{2}z N J m^2 - (zJm + h)\sum_{i=1}^N s_i.$$
A média canônica de um spin desacoplado fornece $m = \langle s_i \rangle = (e^{\beta h_{\text{eff}}} - e^{-\beta h_{\text{eff}}})/(e^{\beta h_{\text{eff}}} + e^{-\beta h_{\text{eff}}}) = \tanh[\beta(zJm + h)]$. Fazendo $h = 0$ e expandindo para $m$ pequeno, obtém-se $m = \frac{T_c}{T}m - \frac{1}{3}\left(\frac{T_c}{T}\right)^3 m^3$, cuja raiz não nula para $T < T_c$ é $m^2 \approx 3(T/T_c)^2(1 - T/T_c) \approx 3(1 - T/T_c)$.

## Exemplo resolvido

Um ferromagneto de Ising cúbico simples 3D ($z = 6$) tem acoplamento de troca $J / k_B = 50\text{ K}$. Encontre $T_c$, a magnetização espontânea $m$ em $T = 288\text{ K}$ pela fórmula próxima de $T_c$ e a suscetibilidade adimensional $k_B T_c \chi$ em $T = 360\text{ K}$.

A temperatura crítica de campo médio é
$$T_c = z\left(\frac{J}{k_B}\right) = 6 \times 50\text{ K} = 300\text{ K}.$$
Em $T = 288\text{ K}$, $1 - T/T_c = 12/300 = 0,04$, o que dá
$$m \approx \sqrt{3(0,04)} = \sqrt{0,12} \approx 0,346.$$
Em $T = 360\text{ K} > T_c$,
$$k_B T_c \chi = \frac{T_c}{T - T_c} = \frac{300}{360 - 300} = 5,0.$$
Verificação dimensional: $T_c$ está em $\text{K}$, enquanto $m$ e $k_B T_c \chi$ são adimensionais.

## Casos limites e validade

Quando $T \to 0$, $\tanh(\beta z J m) \to \pm 1$, saturando para o alinhamento completo $|m| \to 1$. Quando $T \to \infty$, $T_c/T \to 0$ e Curie-Weiss se reduz ao paramagnetismo de Curie sem interação $\chi \to 1/(k_B T)$. A teoria de campo médio despreza as flutuações espaciais dos spins, de modo que superestima $T_c$ (prevendo falsamente uma transição em 1D, onde o valor exato é $T_c = 0$, e fornecendo $4J/k_B$ em vez do valor exato de Onsager $2,269 J/k_B$ em 2D) e fornece expoentes críticos exatos apenas acima da dimensão crítica superior $d \ge 4$.

### Erro comum

Contar duas vezes os enlaces entre vizinhos mais próximos na energia do estado fundamental (escrever $E_0 = -z N J$ em vez de $-\frac{1}{2}z N J$) superestima a energia de ligação por um fator de 2, porque cada enlace conecta dois sítios.

## Conceitos relacionados

Esta aula se apoia em Conjunto canônico e pesos de Boltzmann e em Diagramas de fase, pontos críticos e construção de Maxwell. Ela prepara diretamente para Modelos de spin em rede e medidas de Gibbs em volume finito.
