# Ondas eletromagnéticas em condutores e profundidade pelicular

Quando uma onda eletromagnética penetra em um condutor ôhmico de condutividade $\sigma$, seu campo elétrico oscilante impulsiona correntes de condução livres $\mathbf{J} = \sigma\mathbf{E}$ que dissipam energia eletromagnética na forma de calor de Joule. Consequentemente, a onda não pode se propagar indefinidamente: sua amplitude decai exponencialmente com a profundidade no interior do metal ao longo de um comprimento característico chamado **profundidade pelicular** $\delta$. Correntes de alta frequência e sinais de rádio, portanto, se concentram em uma fina camada superficial de espessura $\delta$, o que obriga engenheiros de micro-ondas a revestir guias de onda com prata de alta condutividade, limita a comunicação de rádio submarina a frequências ultrabaixas e permite que finas folhas metálicas blindem eletrônicos sensíveis.

## Profundidade pelicular de bom condutor a partir da frequência e da condutividade

Em um bom condutor ôhmico, onde a corrente de condução excede em muito a corrente de deslocamento ($\sigma \gg \omega\varepsilon$), o vetor de onda se divide igualmente em parte real de propagação e parte imaginária de atenuação ($k = (1 + i)/\delta$), o que fornece a **profundidade pelicular**
$$\delta = \sqrt{\frac{2}{\omega \mu \sigma}} = \frac{1}{\sqrt{\pi f \mu \sigma}},$$
onde $\mu = \mu_0\mu_r$ e $f = \omega/(2\pi)$. Uma frequência $f$ mais alta ou uma condutividade $\sigma$ mais alta comprime os campos em uma camada mais fina ($\delta \propto 1/\sqrt{f\sigma}$).

## Atenuação exponencial do campo e da potência no interior de um condutor

No interior de um condutor plano que preenche $z \ge 0$, as amplitudes dos campos elétrico e magnético decaem exponencialmente com a profundidade $z$:
$$E(z) = E_0 e^{-z/\delta}, \qquad B(z) = B_0 e^{-z/\delta}.$$
Como a densidade de potência eletromagnética é proporcional a $E^2$, a intensidade da onda se atenua duas vezes mais rápido:
$$I(z) = I_0 e^{-2z/\delta}.$$
Na profundidade $z = \delta$, a amplitude do campo cai para $e^{-1} \approx 36,8\%$, enquanto a potência cai para $e^{-2} \approx 13,5\%$.

## Frequência de transição do condutor e velocidade de fase

A razão adimensional de qualidade $\sigma/(\omega\varepsilon)$ separa bons condutores do regime de mau condutor (dielétrico com perdas), cruzando a unidade na **frequência de transição (de relaxação)**
$$f_c = \frac{\sigma}{2\pi\varepsilon}.$$
No interior de um bom condutor ($f \ll f_c$), a constante de fase é $\operatorname{Re}(k) = 1/\delta$, o que produz uma velocidade de fase drasticamente reduzida e um comprimento de onda comprimido:
$$v_p = \frac{\omega}{\operatorname{Re}(k)} = \omega \delta = \sqrt{\frac{2\omega}{\mu\sigma}}, \qquad \lambda_{\text{cond}} = 2\pi\delta.$$

## Definição

A profundidade pelicular $\delta$ é a distância de penetração ao longo da qual a amplitude do campo elétrico de uma onda plana em um condutor decai por um fator $1/e$ (unidade SI metro, $\text{m}$, dimensão $\text{L}$). A condutividade elétrica $\sigma$ tem unidade SI $\text{S/m} = (\Omega\cdot\text{m})^{-1}$, a permeabilidade $\mu = \mu_0\mu_r$ tem unidade $\text{H/m}$ e a frequência angular $\omega = 2\pi f$ tem unidade $\text{rad/s}$. No interior de um bom condutor, $\mathbf{B}$ fica atrasado em fase em relação a $\mathbf{E}$ em $45^\circ$ ($\pi/4\text{ rad}$) e carrega muito mais densidade de energia do que $\mathbf{E}$.

## Dedução

Combine a lei de Faraday $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t$ com a lei de Ampère-Maxwell em um meio ôhmico linear ($\mathbf{J}_f = \sigma\mathbf{E}$), $\nabla\times\mathbf{B} = \mu\sigma\mathbf{E} + \mu\varepsilon\,\partial\mathbf{E}/\partial t$. Tomando o rotacional da lei de Faraday em um condutor neutro ($\nabla\cdot\mathbf{E} = 0$), obtém-se a equação de onda do telégrafo:
$$\nabla^2\mathbf{E} = \mu\sigma\frac{\partial\mathbf{E}}{\partial t} + \mu\varepsilon\frac{\partial^2\mathbf{E}}{\partial t^2}.$$
Substituindo uma onda plana harmônica $\mathbf{E}(z, t) = \mathbf{E}_0 e^{i(\tilde{k}z - \omega t)}$, obtém-se a relação de dispersão complexa
$$\tilde{k}^2 = \mu\varepsilon\omega^2 + i\mu\sigma\omega = \mu\varepsilon\omega^2\left(1 + i\frac{\sigma}{\omega\varepsilon}\right).$$
No limite de bom condutor ($\sigma/(\omega\varepsilon) \gg 1$), despreze o 1 para obter $\tilde{k}^2 \approx i\mu\sigma\omega$. Usando $\sqrt{i} = (1 + i)/\sqrt{2}$, obtém-se $\tilde{k} = \sqrt{\frac{\omega\mu\sigma}{2}}(1 + i) = \frac{1}{\delta} + \frac{i}{\delta}$, de modo que $e^{i\tilde{k}z} = e^{-z/\delta} e^{iz/\delta}$ e $\delta = \sqrt{2/(\omega\mu\sigma)}$.

## Exemplo resolvido

A água do mar tem condutividade $\sigma = 4,0\text{ S/m}$ e $\mu_r = 1$. Calcule a profundidade pelicular $\delta$ na frequência de rádio VLF submarina $f = 10\text{ kHz} = 1,0 \times 10^4\text{ Hz}$ e determine a fração da intensidade da onda incidente que sobrevive na profundidade $z = 5,0\text{ m}$ ($\mu_0 = 4\pi \times 10^{-7}\text{ H/m}$).

1. Profundidade pelicular:
$$\delta = \frac{1}{\sqrt{\pi f \mu_0 \sigma}} = \frac{1}{\sqrt{\pi(1,0 \times 10^4)(4\pi \times 10^{-7})(4,0)}} = \frac{1}{\sqrt{16\pi^2 \times 10^{-3}}} = \frac{1}{0,3974} \approx 2,52\text{ m}.$$
2. Fração da intensidade em $z = 5,0\text{ m}$ ($2z/\delta = 10,0 / 2,516 \approx 3,974$):
$$\frac{I(5,0\text{ m})}{I_0} = e^{-2z/\delta} = e^{-3,974} \approx 0,0188 \quad (1,88\%).$$
Verificação de unidades: $1/\sqrt{\text{s}^{-1}\cdot(\Omega\cdot\text{s/m})\cdot(\Omega^{-1}\cdot\text{m}^{-1})} = 1/\sqrt{\text{m}^{-2}} = \text{m}$.

## Casos limites e validade

- **Limite de condutor perfeito ($\sigma \to \infty$):** $\delta \to 0$; os campos eletromagnéticos são completamente excluídos do interior e refletem $100\%$ na superfície com perda nula.
- **Transparência de plasma em alta frequência ($\omega > \omega_p$):** acima das frequências de plasma ópticas/UV (e quando $\omega\tau_c \gtrsim 1$ excede a taxa de colisão dos elétrons), a condutividade de Drude torna-se reativa em vez de resistiva e os metais se tornam transparentes ao ultravioleta e aos raios X.

### Erro comum

Usar $e^{-z/\delta}$ em vez de $e^{-2z/\delta}$ para a atenuação de *potência* ou *intensidade* (esquecendo que $I \propto E^2$), ou substituir a frequência linear $f$ diretamente em $\sqrt{2/(\omega\mu\sigma)}$ sem multiplicar por $2\pi$.

## Conceitos relacionados

Esta aula se baseia em Ondas eletromagnéticas planas e polarização e Lei de Ohm, resistividade e efeito Joule. Ela fornece a base para Guias de onda retangulares e frequências de corte.
