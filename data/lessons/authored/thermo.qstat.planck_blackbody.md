# Gás de fótons e radiação de corpo negro de Planck

Ondas eletromagnéticas presas dentro de uma cavidade aquecida entram em equilíbrio com as paredes formando um gás de fótons sem massa de spin 1 com potencial químico $\mu = 0$ (já que as paredes emitem e absorvem fótons livremente). A equipartição clássica atribuía $k_B T$ a infinitos modos de comprimento de onda curto — a catástrofe do ultravioleta — até que Max Planck quantizou a energia dos modos em passos de $\hbar\omega$, deduzindo de uma só vez o espectro exato do corpo negro, a lei de radiação de Stefan-Boltzmann $T^4$ e a lei do deslocamento de Wien.

## Potência radiativa de Stefan-Boltzmann e densidade de energia

Integrando a densidade espectral de energia de Planck sobre todas as frequências, obtém-se a densidade de energia da cavidade $u = U/V$ e a potência total irradiada $\dot{Q}$ por uma superfície de área $A$ e emissividade $\varepsilon \in (0, 1]$:
$$u = \frac{4\sigma}{c}T^4, \qquad \dot{Q}_{\text{emit}} = \varepsilon \sigma A T^4, \qquad \dot{Q}_{\text{net}} = \varepsilon \sigma A (T^4 - T_0^4),$$
onde $\sigma = \frac{\pi^2 k_B^4}{60 \hbar^3 c^2} = 5,670 \times 10^{-8}\text{ W/(m}^2\cdot\text{K}^4)$.

## Lei do deslocamento de Wien para o comprimento de onda de pico

Maximizando a densidade de Planck em comprimento de onda $u_\lambda(\lambda, T) \propto \lambda^{-5}[e^{hc/(\lambda k_B T)} - 1]^{-1}$, obtém-se $x = hc/(\lambda_{\max} k_B T) \approx 4,965$, o que fornece a **lei do deslocamento de Wien**:
$$\lambda_{\max} T = b = 2,898 \times 10^{-3}\text{ m}\cdot\text{K}.$$
Corpos mais quentes deslocam o pico de emissão proporcionalmente para comprimentos de onda mais curtos (mais azuis).

## Pressão de radiação e entropia do gás de fótons

Como os fótons têm dispersão linear $E = pc$, sua pressão isotrópica é $P = u/3$. Combinando $U = a V T^4$ ($a = 4\sigma/c$) com $dU = T\,dS - P\,dV$, obtêm-se a entropia do fóton e a lei de expansão adiabática:
$$P = \frac{1}{3}a T^4, \qquad S = \frac{4}{3}a V T^3, \qquad V T^3 = \text{const (isentrópico)}.$$

## Definição

**Constante de Stefan-Boltzmann** $\sigma = 5,670 \times 10^{-8}\text{ W/(m}^2\cdot\text{K}^4)$, **constante de Wien** $b = 2,898 \times 10^{-3}\text{ m}\cdot\text{K}$, **densidade de energia** $u$ ($\text{J/m}^3$), **pressão de radiação** $P$ ($\text{Pa}$) e **emissividade** $\varepsilon$ (adimensional).

## Dedução

Uma cavidade 3D de volume $V$ tem 2 polarizações de fóton ($g_s = 2$) com dispersão $\varepsilon = \hbar\omega = \hbar c k$, o que fornece a densidade de estados $g(\omega) = V \omega^2 / (\pi^2 c^3)$. Multiplicando pela energia $\hbar\omega$ e pela ocupação de Bose-Einstein com $\mu = 0$, $[e^{\beta\hbar\omega} - 1]^{-1}$, obtém-se a lei de Planck:
$$u = \frac{U}{V} = \frac{\hbar}{\pi^2 c^3}\int_0^\infty \frac{\omega^3\,d\omega}{e^{\beta\hbar\omega} - 1} = \frac{(k_B T)^4}{\pi^2 \hbar^3 c^3}\int_0^\infty \frac{x^3\,dx}{e^x - 1} = \frac{\pi^2 k_B^4}{15 \hbar^3 c^3}T^4 = \frac{4\sigma}{c}T^4,$$
usando $\int_0^\infty \frac{x^3\,dx}{e^x - 1} = \frac{\pi^4}{15}$. O fluxo que escapa por uma pequena abertura é $I = \frac{c}{4}u = \sigma T^4$. Integrando $dS = (dU + P\,dV)/T$ com $V$ fixo, obtém-se $S = \int_0^T (4a V T'^3 / T')\,dT' = \frac{4}{3}a V T^3$.

## Exemplo resolvido

Uma esfera de corpo negro ($\varepsilon = 1$) com área superficial $A = 0,25\text{ m}^2$ é aquecida até $T = 1000\text{ K}$ em uma câmara evacuada com paredes frias a $T_0 \approx 0\text{ K}$. Determine sua potência irradiada $\dot{Q}$ e o comprimento de onda de pico $\lambda_{\max}$ ($\sigma = 5,67 \times 10^{-8}\text{ W/(m}^2\cdot\text{K}^4)$, $b = 2,90 \times 10^{-3}\text{ m}\cdot\text{K}$).

Substituindo nas leis de Stefan-Boltzmann e de Wien:
$$\dot{Q} = \sigma A T^4 = (5,67 \times 10^{-8})(0,25)(1000)^4 = 1,418 \times 10^4\text{ W} = 14,18\text{ kW},$$
$$\lambda_{\max} = \frac{b}{T} = \frac{2,90 \times 10^{-3}\text{ m}\cdot\text{K}}{1000\text{ K}} = 2,90 \times 10^{-6}\text{ m} = 2,90\ \mu\text{m}.$$
Verificação dimensional: $[\text{W/(m}^2\cdot\text{K}^4)]\cdot\text{m}^2\cdot\text{K}^4 = \text{W}$ e $(\text{m}\cdot\text{K})/\text{K} = \text{m}$.

## Casos limites e validade

No limite de baixa frequência $\hbar\omega \ll k_B T$, $e^{\beta\hbar\omega} - 1 \approx \beta\hbar\omega$ recupera a lei clássica de Rayleigh-Jeans $u_\omega \propto \omega^2 k_B T$. No limite de alta frequência $\hbar\omega \gg k_B T$, $u_\omega \propto \omega^3 e^{-\beta\hbar\omega}$ decai exponencialmente (regime de Wien), curando a catástrofe do ultravioleta. Observe que $S \propto T^3 \to 0$ quando $T \to 0$, obedecendo automaticamente à terceira lei.

### Erro comum

Calcular a troca líquida de calor por radiação como $\varepsilon \sigma A (T - T_0)^4$ em vez de $\varepsilon \sigma A (T^4 - T_0^4)$ gera um erro algébrico enorme (para $T = 600\text{ K}$ e $T_0 = 300\text{ K}$, $600^4 - 300^4 = 15 \times 300^4$, e não $300^4$).

## Conceitos relacionados

Esta aula se baseia em Estatística de Bose-Einstein e limites do potencial químico e Cavidades ressonantes eletromagnéticas e fator de qualidade. Ela leva diretamente a Fônons e o modelo de Debye para sólidos e Quanta de luz e o efeito fotoelétrico.
