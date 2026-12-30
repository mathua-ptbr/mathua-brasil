# Equação da onda eletromagnética no vácuo

No espaço livre de fontes ($\rho = 0$, $\mathbf{J} = \mathbf{0}$), as duas equações rotacionais de Maxwell acoplam $\mathbf{E}$ e $\mathbf{B}$ em um ciclo de realimentação autossustentável: um campo magnético variável gera um campo elétrico rotacional, que por sua vez gera um campo magnético rotacional, impulsionando ambos os campos adiante sem qualquer meio de suporte. Eliminando qualquer um dos campos, obtém-se a equação de onda clássica tridimensional exata com velocidade de propagação $c = 1/\sqrt{\mu_0\varepsilon_0} \approx 2,998 \times 10^8\text{ m/s}$. A descoberta de Maxwell de que essa constante eletromagnética coincidia com a velocidade da luz medida unificou a eletricidade, o magnetismo e a óptica em uma única teoria.

## Velocidade, frequência e comprimento de onda no vácuo

Toda onda eletromagnética harmônica no vácuo obedece à relação de dispersão linear
$$\omega = c k, \qquad c = \lambda f = \frac{1}{\sqrt{\mu_0 \varepsilon_0}} \approx 3,00 \times 10^8\text{ m/s},$$
onde $f$ é a frequência ($\text{Hz}$), $\lambda$ é o comprimento de onda ($\text{m}$), $\omega = 2\pi f$ é a frequência angular ($\text{rad/s}$) e $k = 2\pi/\lambda$ é o número de onda ($\text{rad/m}$). Em todo o espectro eletromagnético — das ondas de rádio aos raios gama — todas as frequências viajam exatamente à mesma velocidade $c$ no vácuo.

## Velocidade da onda e índice de refração em meios não magnéticos

Dentro de um meio linear, isotrópico e sem perdas, de permissividade relativa $\kappa$ e permeabilidade relativa $\mu_r$, substituindo $\varepsilon_0 \to \kappa\varepsilon_0$ e $\mu_0 \to \mu_r\mu_0$, a velocidade da onda diminui para
$$v = \frac{1}{\sqrt{\mu\varepsilon}} = \frac{c}{n}, \qquad n = \sqrt{\kappa \mu_r}.$$
Quando uma onda passa do vácuo para um meio de índice de refração $n$, sua frequência $f$ permanece fixa pelo casamento de condições de contorno, enquanto seu comprimento de onda se comprime para $\lambda_{\text{med}} = \lambda_0 / n$.

## Razão de amplitude entre os campos elétrico e magnético transversais

As leis de Gauss no espaço livre de fontes ($\nabla\cdot\mathbf{E} = 0$, $\nabla\cdot\mathbf{B} = 0$) forçam as ondas eletromagnéticas planas a serem estritamente **transversais**: tanto $\mathbf{E}$ quanto $\mathbf{B}$ oscilam perpendicularmente à direção de propagação $\hat{\mathbf{k}}$ e entre si ($\hat{\mathbf{k}}\times\mathbf{E} = v\mathbf{B}$). Suas magnitudes permanecem travadas em fase com razão constante
$$\frac{E_0}{B_0} = c \quad (\text{vácuo}), \qquad \frac{E_0}{B_0} = v = \frac{c}{n} \quad (\text{meio linear}).$$

## Definição

As equações homogêneas da onda eletromagnética no vácuo são
$$\nabla^2 \mathbf{E} - \frac{1}{c^2}\frac{\partial^2 \mathbf{E}}{\partial t^2} = \mathbf{0}, \qquad \nabla^2 \mathbf{B} - \frac{1}{c^2}\frac{\partial^2 \mathbf{B}}{\partial t^2} = \mathbf{0}.$$
A velocidade $c$ tem unidade SI $\text{m/s}$, o comprimento de onda $\lambda$ tem unidade $\text{m}$, a frequência $f$ tem unidade hertz ($\text{Hz} = \text{s}^{-1}$), o número de onda $k = 2\pi/\lambda$ tem unidade $\text{rad/m}$ e o índice de refração $n = c/v$ é adimensional. A terna dextrógira $(\mathbf{E}, \mathbf{B}, \hat{\mathbf{k}})$ satisfaz $\mathbf{E}\times\mathbf{B} \parallel \hat{\mathbf{k}}$.

## Dedução

Tome o rotacional da lei de Faraday $\nabla\times\mathbf{E} = -\partial\mathbf{B}/\partial t$ no vácuo livre de fontes ($\rho = 0, \mathbf{J} = \mathbf{0}$):
$$\nabla\times(\nabla\times\mathbf{E}) = -\frac{\partial}{\partial t}(\nabla\times\mathbf{B}).$$
Aplique a identidade vetorial $\nabla\times(\nabla\times\mathbf{E}) = \nabla(\nabla\cdot\mathbf{E}) - \nabla^2\mathbf{E}$ no lado esquerdo (usando $\nabla\cdot\mathbf{E} = 0$) e substitua a lei de Ampère-Maxwell livre de fontes $\nabla\times\mathbf{B} = \mu_0\varepsilon_0\,\partial\mathbf{E}/\partial t$ no lado direito:
$$-\nabla^2\mathbf{E} = -\mu_0\varepsilon_0 \frac{\partial^2\mathbf{E}}{\partial t^2} \implies \nabla^2\mathbf{E} = \mu_0\varepsilon_0 \frac{\partial^2\mathbf{E}}{\partial t^2}.$$
Comparando com a equação de onda padrão $\nabla^2 u = (1/v^2)\partial^2 u/\partial t^2$, identifica-se a velocidade da onda $c = 1/\sqrt{\mu_0\varepsilon_0}$. Repetindo os mesmos passos a partir de $\nabla\times(\nabla\times\mathbf{B})$, obtém-se a equação de onda correspondente para $\mathbf{B}$.

## Exemplo resolvido

Um transmissor de rádio irradia no vácuo à frequência $f = 150\text{ MHz} = 1,50 \times 10^8\text{ Hz}$ com campo elétrico de pico $E_0 = 4,5\text{ V/m}$. Determine o comprimento de onda no vácuo $\lambda_0$, o número de onda $k$, o campo magnético de pico $B_0$ e o comprimento de onda $\lambda_{\text{med}}$ quando a onda entra em polietileno sem perdas ($\kappa = 2,25$, $\mu_r = 1$). Considere $c = 3,00 \times 10^8\text{ m/s}$.

1. Comprimento de onda no vácuo: $\lambda_0 = c/f = (3,00 \times 10^8\text{ m/s}) / (1,50 \times 10^8\text{ s}^{-1}) = 2,00\text{ m}$.
2. Número de onda: $k = 2\pi/\lambda_0 = \pi \approx 3,14\text{ rad/m}$.
3. Campo magnético de pico: $B_0 = E_0/c = 4,5 / (3,00 \times 10^8) = 1,5 \times 10^{-8}\text{ T} = 15\text{ nT}$.
4. Índice de refração $n = \sqrt{2,25} = 1,50$, então o comprimento de onda dentro do polietileno é $\lambda_{\text{med}} = \lambda_0 / n = 2,00 / 1,50 \approx 1,33\text{ m}$.
Verificação de unidades: $(\text{V/m})/(\text{m/s}) = \text{V}\cdot\text{s/m}^2 = \text{T}$, e $1/\sqrt{(\text{H/m})(\text{F/m})} = \text{m/s}$.

## Casos limites e validade

- **Limite estático ($\omega \to 0, \lambda \to \infty$):** A segunda derivada temporal se anula e a equação de onda se reduz à equação de Laplace $\nabla^2\mathbf{E} = \mathbf{0}$.
- **Meios dispersivos e absorventes:** Em vidro óptico real, $\kappa(\omega)$ varia com a frequência, de modo que a permissividade estática $\kappa(0)$ (por exemplo, $\kappa_{\text{água}}(0) \approx 80$) NÃO prediz o índice de refração óptico ($n_{\text{água}} \approx 1,33$ em comprimentos de onda visíveis, pois a rotação dipolar não consegue acompanhar oscilações de $5 \times 10^{14}\text{ Hz}$).

### Erro comum

Supor que a frequência da onda $f$ muda quando a luz entra no vidro (a frequência permanece fixa através de uma fronteira estacionária, enquanto a velocidade $v$ e o comprimento de onda $\lambda$ caem por um fator $1/n$), ou usar a constante dielétrica estática $\kappa(0)$ em frequências ópticas sem verificar a dispersão.

## Conceitos relacionados

Esta aula se baseia nas Equações de Maxwell na forma diferencial e na Equação de onda e solução de d'Alembert. Ela fornece a base para Ondas eletromagnéticas planas e polarização e para Potenciais retardados e propagação causal.
