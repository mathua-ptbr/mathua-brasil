# Pacotes de ondas gaussianos e dispersão

Uma única onda plana de de Broglie $e^{i(kx - \omega t)}$ carrega momento exato $\hbar k$, mas se espalha uniformemente por todo o espaço, de modo que não pode descrever uma partícula localizada. Localizar uma partícula quântica exige superpor uma faixa contínua de números de onda por meio de síntese de Fourier para construir um pacote de ondas. O pacote de ondas gaussiano é o protótipo canônico: sua transformada de Fourier é novamente gaussiana, ele satura $\sigma_x\sigma_p = \hbar/2$ em $t = 0$ e sua evolução temporal de partícula livre se fecha analiticamente, mostrando o movimento do centro em $v_g = p_0/m$ juntamente com o alargamento dispersivo.

## Dualidade de Fourier e larguras iniciais do pacote

Um pacote gaussiano sem chirp com desvio padrão inicial de posição $\sigma_0$ tem uma distribuição gaussiana de números de onda com desvio padrão $\sigma_k = 1/(2\sigma_0)$ e dispersão de momento $\sigma_p = \hbar/(2\sigma_0)$. Estreitar $\sigma_0$ alarga inversamente $\sigma_p$.

## Espalhamento do pacote de ondas de partícula livre

Sob dispersão livre $\omega(k) = \hbar k^2/(2m)$, as componentes de número de onda mais rápidas se adiantam em relação às mais lentas. O centro de massa se move classicamente em $x_c(t) = (\hbar k_0/m)t$, enquanto a largura espacial se expande como $\sigma_x(t) = \sigma_0\sqrt{1 + (t/\tau)^2}$ com tempo de espalhamento $\tau = 2 m \sigma_0^2/\hbar$.

## Escala de tempo de espalhamento entre regimes de massa

Como $\tau = 2 m \sigma_0^2/\hbar$ escala linearmente com a massa e quadraticamente com a largura, um elétron localizado em $0,1\,\mathrm{nm}$ dobra sua largura em femtossegundos, enquanto uma bolinha de gude de $1\,\mathrm{g}$ localizada em $1\,\mu\mathrm{m}$ leva mais tempo do que a idade do universo para se espalhar.

## Definição

Em $t = 0$, um pacote gaussiano unidimensional normalizado ($\mathrm{m^{-1/2}}$) de largura $\sigma_0 > 0$ ($\mathrm{m}$) e momento $p_0 = \hbar k_0$ é $\psi(x,0) = (2\pi\sigma_0^2)^{-1/4}\exp[-x^2/(4\sigma_0^2) + i k_0 x]$. Sua dispersão de momento e largura de evolução livre no instante $t$ ($\mathrm{s}$) obedecem
$$\sigma_p = \frac{\hbar}{2\sigma_0}, \qquad \sigma_x(t) = \sigma_0\sqrt{1 + \left(\frac{t}{\tau}\right)^2}, \qquad \tau = \frac{2 m \sigma_0^2}{\hbar}.$$

## Dedução

Completar o quadrado na transformada de Fourier fornece $\tilde{\psi}(k) = (2\sigma_0^2/\pi)^{1/4}\exp[-\sigma_0^2(k - k_0)^2]$, de modo que $|\tilde{\psi}(k)|^2$ tem variância $\sigma_k^2 = 1/(4\sigma_0^2)$ e $\sigma_p = \hbar/(2\sigma_0)$. Multiplicar por $e^{-i\hbar k^2 t/(2m)}$ substitui $\sigma_0^2$ por $\alpha(t) = \sigma_0^2 + i\hbar t/(2m)$ ao inverter, resultando no centro de massa $x_c(t) = (\hbar k_0/m)t$ e na variância $\sigma_x^2(t) = |\alpha(t)|^2/\sigma_0^2 = \sigma_0^2[1 + (t/\tau)^2]$.

## Exemplo resolvido

Um pacote gaussiano livre tem $\sigma_0 = 3,0\,\mathrm{nm}$, tempo de espalhamento $\tau = 4,0\,\mathrm{ns}$ e velocidade média $v_0 = 5,0 \times 10^5\,\mathrm{m/s}$. Encontre $x_c$ e $\sigma_x$ em $t = 3,0\,\mathrm{ns}$, além do tempo para triplicar a largura.

1. Centro de massa: $x_c = (5,0 \times 10^5\,\mathrm{m/s})(3,0 \times 10^{-9}\,\mathrm{s}) = 1,5\,\mathrm{mm}$.
2. Largura ($t/\tau = 0,75$): $\sigma_x = 3,0\sqrt{1 + 0,75^2} = 3,0(1,25) = 3,75\,\mathrm{nm}$. Verificação de unidades: o radical adimensional deixa $\mathrm{nm}$.
3. Triplicar ($\sigma_x = 3\sigma_0$): $1 + (t/\tau)^2 = 9 \implies t = \sqrt{8}\,\tau \approx 11,31\,\mathrm{ns}$.

## Casos limites e validade

Para $t \ll \tau$, $\sigma_x(t) \approx \sigma_0[1 + t^2/(2\tau^2)]$ permanece quase rígido. Para $t \gg \tau$, $\sigma_x(t) \approx (\sigma_p/m)t$ coincide com o espalhamento balístico de um ensemble clássico. Quando $\hbar \to 0$ ou $m \to \infty$, $\tau \to \infty$ e o espalhamento desaparece. A evolução livre pressupõe $V = 0$; um potencial harmônico produz estados coerentes que não se espalham.

### Erro comum

Um erro comum é pensar que a dispersão de momento $\sigma_p$ também cresce com o tempo durante a evolução livre. A propagação livre multiplica $\tilde{\psi}(k)$ apenas por uma fase de módulo unitário $e^{-i\omega(k)t}$, mantendo $|\tilde{\psi}(k,t)|^2$ e $\sigma_p$ estritamente constantes, enquanto $\sigma_x(t)$ cresce.

## Conceitos relacionados

Esta aula se apoia em ondas de matéria de de Broglie e difração de elétrons, relações de dispersão, velocidade de fase e velocidade de grupo e transformadas de Fourier e EDOs. Ela leva diretamente à relação de incerteza posição-momento de Heisenberg e a funções de onda e à interpretação probabilística de Born.
