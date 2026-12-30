# Distribuição de velocidades de Maxwell-Boltzmann

Moléculas em equilíbrio térmico não compartilham todas a mesma velocidade: colisões incessantes as distribuem por um espectro suave e assimétrico, desde partículas quase estacionárias até raros casos extremos de alta velocidade que impulsionam reações químicas e a escape atmosférico. James Clerk Maxwell e Ludwig Boltzmann derivaram essa densidade exata de velocidades combinando o espaço de velocidades tridimensional isotrópico com pesos de Boltzmann exponenciais. Ela vale para qualquer gás clássico diluído em equilíbrio.

## Velocidades características v_p, v_avg e v_rms

Em três dimensões, a densidade de probabilidade de velocidade de Maxwell-Boltzmann é
$$f(v) = 4\pi \left(\frac{m}{2\pi k_B T}\right)^{3/2} v^2 \exp\!\left(-\frac{m v^2}{2 k_B T}\right).$$
Três velocidades de referência caracterizam esse pico assimétrico:
$$v_p = \sqrt{\frac{2 k_B T}{m}}, \qquad \langle v \rangle = \sqrt{\frac{8 k_B T}{\pi m}}, \qquad v_{\text{rms}} = \sqrt{\frac{3 k_B T}{m}}.$$
Como a cauda de alta velocidade desloca a distribuição para a direita, $v_p < \langle v \rangle < v_{\text{rms}}$ sempre.

## Razão entre velocidades moleculares e escala com a temperatura

As razões entre as velocidades características são constantes universais independentes da massa do gás e da temperatura:
$$v_p : \langle v \rangle : v_{\text{rms}} = 1 : \frac{2}{\sqrt{\pi}} : \sqrt{\frac{3}{2}} \approx 1 : 1,128 : 1,225.$$
Como $\int_0^\infty f(v)\,dv = 1$, aquecer o gás desloca $v_p \propto \sqrt{T}$ para a direita enquanto achata a altura do pico ($\propto T^{-1/2}$).

## Componentes gaussianas da velocidade e probabilidade de velocidade

Cada componente cartesiana $v_x, v_y, v_z$ segue uma gaussiana independente de média zero com variância $\sigma^2 = k_B T / m$:
$$g(v_x) = \sqrt{\frac{m}{2\pi k_B T}}\exp\!\left(-\frac{m v_x^2}{2 k_B T}\right).$$
Multiplicar $g(v_x)g(v_y)g(v_z)$ pelo volume esférico da casca de velocidades $4\pi v^2\,dv$ cria o fator $v^2$ que suprime $v \to 0$.

## Definição

A **densidade de probabilidade de velocidade** $f(v)$ tem unidade SI $\text{s/m}$ (dimensão $\text{L}^{-1}\text{T}$), de modo que $f(v)\,dv$ é adimensional e $\int_0^\infty f(v)\,dv = 1$. Aqui $m$ é a massa da partícula ($\text{kg}$), $T$ é a temperatura absoluta ($\text{K}$) e $v \ge 0$ é a velocidade ($\text{m/s}$).

## Dedução

Em equilíbrio térmico, a probabilidade de uma única molécula ter velocidade em $d^3\mathbf{v}$ é proporcional ao peso de Boltzmann $\exp[-m(v_x^2 + v_y^2 + v_z^2)/(2k_B T)]\,dv_x\,dv_y\,dv_z$. Normalizando cada gaussiana 1D usando $\int_{-\infty}^{\infty} e^{-\alpha u^2}\,du = \sqrt{\pi/\alpha}$ com $\alpha = m/(2k_B T)$ obtém-se a constante de normalização $(m/(2\pi k_B T))^{3/2}$. Convertendo para coordenadas esféricas de velocidade $d^3\mathbf{v} = 4\pi v^2\,dv$ obtém-se $f(v)$. Igualando $df/dv = 0$ resulta $2v - (mv^3/k_B T) = 0 \implies v_p = \sqrt{2k_B T/m}$. Integrando $\langle v \rangle = \int_0^\infty v f(v)\,dv$ usando $\int_0^\infty x^3 e^{-\alpha x^2}\,dx = 1/(2\alpha^2)$ obtém-se $\sqrt{8k_B T/(\pi m)}$.

## Exemplo resolvido

Moléculas de nitrogênio ($M = 0,0280\text{ kg/mol}$) estão a $T = 300\text{ K}$ ($R = 8,314\text{ J/(mol}\cdot\text{K)}$). Calcule $v_p$, $\langle v \rangle$ e $v_{\text{rms}}$.

Primeiro calcule $v_p$:
$$v_p = \sqrt{\frac{2RT}{M}} = \sqrt{\frac{2(8,314)(300)}{0,0280}} = \sqrt{1,7816 \times 10^5} = 422,1\text{ m/s}.$$
Usando as razões exatas:
$$\langle v \rangle = v_p \frac{2}{\sqrt{\pi}} = 422,1 \times 1,1284 = 476,3\text{ m/s}, \qquad v_{\text{rms}} = v_p \sqrt{\frac{3}{2}} = 422,1 \times 1,2247 = 517,0\text{ m/s}.$$
Verificação dimensional: $\sqrt{(\text{J/mol})/(\text{kg/mol})} = \text{m/s}$, e $422,1 < 476,3 < 517,0$ confirma a ordenação pela assimetria.

## Casos limites e validade

Quando $v \to 0$, $f(v) \propto v^2 \to 0$ mesmo que $g(v_x)$ tenha pico em $v_x = 0$, porque a área da casca de velocidades $4\pi v^2$ se anula na origem. Quando $v \to \infty$, a cauda gaussiana decai exponencialmente, embora, no regime não relativístico, ela se estenda formalmente além de $c$ (exigindo a distribuição relativística de Maxwell-Juttner quando $k_B T \gtrsim 0,1 mc^2$). Em gases quânticos densos, as distribuições de Fermi-Dirac ou Bose-Einstein substituem a de Maxwell-Boltzmann.

### Erro comum

Supor que a velocidade mais provável $v_p$ é zero porque a distribuição de velocidades 1D $g(v_x)$ tem pico em $v_x = 0$ ignora o fator de espaço de fase 3D $4\pi v^2$. Existe apenas um vetor velocidade com $v = 0$, enquanto cascas esféricas de velocidade maior contêm quadraticamente mais estados de velocidade.

## Conceitos relacionados

Esta aula se baseia em Teoria cinética da pressão e temperatura do gás ideal e A família exponencial. Ela prepara diretamente para Seção de choque de colisão, caminho livre médio e transporte.
