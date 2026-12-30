# Desvio de Coriolis e movimento de Foucault

Os furacões giram no sentido anti-horário no Hemisfério Norte e no sentido horário no Hemisfério Sul, os projéteis de artilharia de longo alcance derivam sistematicamente para o lado e o pêndulo de Paris de Léon Foucault, em 1851, girava continuamente seu plano de oscilação sob a cúpula do Panteão — fornecendo a primeira prova laboratorial direta da rotação da Terra sem olhar para o céu. Cada um desses fenômenos em escala planetária decorre das projeções horizontal e vertical da força de Coriolis sobre uma esfera em rotação.

## Definição

Em um planeta esférico que gira para o leste com velocidade angular $\Omega > 0$ ($\text{rad/s}$; para a Terra, $\Omega \approx 7{,}292 \times 10^{-5}\text{ rad/s}$) na latitude geográfica $\lambda \in [-\pi/2, \pi/2]$ (positiva ao norte, negativa ao sul), defina eixos cartesianos locais: $+x$ para o leste, $+y$ para o norte e $+z$ verticalmente para cima. Nessas coordenadas,
$$\boldsymbol{\Omega} = (0, \Omega\cos\lambda, \Omega\sin\lambda).$$
O parâmetro de Coriolis é $f = 2\Omega\sin\lambda$ ($\text{s}^{-1}$, dimensão $[T]^{-1}$). Para o movimento horizontal $\mathbf{v}' = (v_E, v_N, 0)$ ($\text{m/s}$), as componentes horizontais da aceleração de Coriolis são $a_{\text{Cor},E} = f v_N$ e $a_{\text{Cor},N} = -f v_E$, que sempre desviam o movimento para a direita no Hemisfério Norte ($\lambda > 0$) e para a esquerda no Hemisfério Sul ($\lambda < 0$).

## Desvio horizontal de Coriolis e escala de Rossby

Um projétil lançado horizontalmente com velocidade $v_0$ durante um curto tempo de voo $t$ (ou distância $d = v_0 t$) sofre uma aceleração lateral quase constante $a_\perp = 2\Omega v_0\sin\lambda$, produzindo um desvio lateral
$$\Delta s = \frac{1}{2}a_\perp t^2 = \Omega v_0 t^2 \sin\lambda = \frac{\Omega d^2\sin\lambda}{v_0}.$$
Na dinâmica dos oceanos e da atmosfera, o número de Rossby adimensional $\text{Ro} = U/(f L)$ compara os termos inerciais aos de Coriolis; quando $\text{Ro} \ll 1$, os gradientes de pressão equilibram a força de Coriolis no escoamento geostrófico.

## Desvio para o leste de um corpo em queda livre

Solte uma pedra a partir do repouso a uma altura $h$ ($\text{m}$) acima da superfície da Terra (desprezando a resistência do ar). Ao cair para baixo ($v_z \approx -gt$), a componente para o norte $\Omega_y = \Omega\cos\lambda$ cria uma aceleração de Coriolis para o leste $a_x = 2\Omega\cos\lambda\,(gt)$. Integrando duas vezes ao longo do tempo de queda $t = \sqrt{2h/g}$, obtém-se o famoso desvio para o leste:
$$\Delta x_{\text{east}} = \frac{1}{3}\Omega g t^3 \cos\lambda = \frac{1}{3}\Omega\cos\lambda\sqrt{\frac{8h^3}{g}}.$$

## Taxa de precessão do pêndulo de Foucault

Para um pêndulo longo de comprimento $\ell$ oscilando com pequena amplitude horizontal na latitude $\lambda$, a componente vertical $\Omega_z = \Omega\sin\lambda$ gira lentamente o plano de oscilação no sentido horário no Hemisfério Norte com velocidade angular
$$\omega_F = \Omega\sin\lambda, \qquad T_F = \frac{2\pi}{|\Omega\sin\lambda|} = \frac{T_{\text{sidereal}}}{|\sin\lambda|}.$$

## Dedução

Escreva as equações de movimento horizontais de pequeno ângulo para um pêndulo de Foucault de frequência natural $\omega_0 = \sqrt{g/\ell} \gg \Omega$:
$$\ddot{x} - 2\Omega_z\dot{y} + \omega_0^2 x = 0, \qquad \ddot{y} + 2\Omega_z\dot{x} + \omega_0^2 y = 0,$$
onde $\Omega_z = \Omega\sin\lambda$. Combine na coordenada complexa $u = x + i y$:
$$\ddot{u} + 2i\Omega_z\dot{u} + \omega_0^2 u = 0.$$
Substituindo $u(t) = w(t)e^{-i\Omega_z t}$, elimina-se o termo de primeira derivada e obtém-se $\ddot{w} + (\omega_0^2 + \Omega_z^2)w = 0$. Como $\Omega_z \ll \omega_0$, $w(t)$ descreve uma oscilação retilínea no referencial em rotação, enquanto o fator $e^{-i\Omega_z t}$ gira o plano de oscilação no sentido horário à taxa $\omega_F = \Omega\sin\lambda$.

## Exemplo resolvido

Um planeta gira com velocidade angular $\Omega = 1{,}0 \times 10^{-4}\text{ rad/s}$ e gravidade $g = 10\text{ m/s}^2$. Na latitude $\lambda = 30^\circ$ ($\sin 30^\circ = 0{,}5$, $\cos 30^\circ \approx 0{,}866$), determine: (1) a aceleração horizontal de Coriolis sobre um vento que sopra para o norte a $v_N = 20\text{ m/s}$; (2) a velocidade angular de precessão de Foucault $\omega_F$; e (3) o desvio para o leste de uma bola solta por $t = 6\text{ s}$ no equador ($\lambda = 0^\circ$).

Primeiro, $f = 2\Omega\sin 30^\circ = 2(10^{-4})(0{,}5) = 1{,}0 \times 10^{-4}\text{ s}^{-1}$, logo $a_{\text{Cor},E} = f v_N = (10^{-4}\text{ s}^{-1})(20\text{ m/s}) = 2{,}0 \times 10^{-3}\text{ m/s}^2$ para o leste. Segundo, $\omega_F = \Omega\sin 30^\circ = 5{,}0 \times 10^{-5}\text{ rad/s}$. Terceiro, no equador ($\cos 0^\circ = 1$),
$$\Delta x_{\text{east}} = \frac{1}{3}(10^{-4})(10)(6)^3 = \frac{1}{3}(10^{-3})(216) = 0{,}072\text{ m} = 7{,}2\text{ cm}.$$
Verificação dimensional: $(\text{s}^{-1})(\text{m/s}^2)(\text{s}^3) = \text{m}$.

## Casos limites e validade

No equador ($\lambda = 0^\circ$), $\sin\lambda = 0$, de modo que o desvio horizontal de Coriolis e a precessão de Foucault se anulam ($T_F \to \infty$), enquanto o desvio para o leste na queda atinge seu máximo ($\cos 0^\circ = 1$). Nos polos ($\lambda = \pm 90^\circ$), a precessão de Foucault atinge a taxa de rotação planetária completa ($T_F = T_{\text{sidereal}} \approx 23{,}93\text{ h}$), enquanto o desvio para o leste na queda se anula. As fórmulas de primeira ordem desprezam correções de $O(\Omega^2)$, a resistência do ar e a deriva elíptica do corpo do pêndulo.

### Erro comum

Os estudantes frequentemente afirmam que os ralos domésticos giram em sentidos opostos ao longo do equador por causa da força de Coriolis. Para uma bacia de $0{,}3\text{ m}$ com $v \sim 0{,}3\text{ m/s}$, o número de Rossby $\text{Ro} = v/(fL) \sim 10^4 \gg 1$: o redemoinho inicial e a geometria da bacia superam o efeito de Coriolis da Terra em quatro ordens de magnitude.

## Conceitos relacionados

Esta aula baseia-se em Referenciais em rotação e forças fictícias. Ela se conecta à dinâmica do oscilador harmônico simples e à dinâmica dos fluidos geofísicos.
