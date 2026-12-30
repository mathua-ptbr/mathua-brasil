# Ondas de matéria de de Broglie e difração de elétrons

Como as ondas eletromagnéticas carregam energia do tipo partícula $E = hf$ e momento $p = h/\lambda$, Louis de Broglie propôs em 1924 que partículas materiais — elétrons, nêutrons e átomos — carregam simetricamente propriedades ondulatórias com comprimento de onda $\lambda = h/p$. Três anos depois, Davisson e Germer observaram picos de difração de Bragg de elétrons de baixa energia espalhados por níquel, enquanto G. P. Thomson registrou anéis de difração de elétrons através de uma folha de ouro. A difração de ondas de matéria hoje impulsiona microscópios eletrônicos com resolução de picômetros e a interferometria molecular.

## Comprimento de onda e momento de de Broglie

Toda partícula de momento de módulo $p$ carrega comprimento de onda $\lambda = h/p$ e número de onda $k = p/\hbar$. No regime não relativístico ($K = p^2/(2m)$), $\lambda = h/\sqrt{2mK}$; a energia cinética fixa, partículas mais pesadas têm comprimentos de onda mais curtos.

## Tensão de aceleração e comprimento de onda do elétron

Um elétron acelerado a partir do repouso por uma tensão $V$ ganha energia cinética $K = eV$ (para $eV \ll m_e c^2 = 511\,\mathrm{keV}$), o que dá $\lambda = h/\sqrt{2 m_e e V} \approx 1{,}226\,\mathrm{nm}/\sqrt{V/\mathrm{V}}$. Mesmo $V = 100\,\mathrm{V}$ produz $\lambda \approx 0{,}123\,\mathrm{nm}$, comparável aos espaçamentos cristalinos.

## Difração de Bragg em cristais de ondas de matéria

Ondas de matéria de comprimento de onda $\lambda$ incidindo sobre planos cristalinos separados por $d$ a um ângulo rasante $\theta$ (medido a partir dos planos) interferem construtivamente quando $2d\sin\theta = n\lambda$ ($n = 1, 2, 3, \dots$), verificando diretamente $\lambda \propto V^{-1/2}$.

## Definição

Para uma partícula de massa $m > 0$ ($\mathrm{kg}$) e momento de módulo $p > 0$ ($\mathrm{kg\cdot m/s}$, dimensão $M L T^{-1}$), com $\hbar = h/(2\pi) = 1{,}0546 \times 10^{-34}\,\mathrm{J\cdot s}$, o comprimento de onda de de Broglie ($\mathrm{m}$, dimensão $L$) e o número de onda ($\mathrm{rad/m}$) são
$$\lambda = \frac{h}{p}, \qquad k = \frac{p}{\hbar}, \qquad \lambda_{\text{NR}} = \frac{h}{\sqrt{2 m K}}, \qquad 2 d \sin\theta = n\lambda \quad (n \in \mathbb{Z}^+).$$
No regime relativístico, $p = \sqrt{K^2 + 2 K m c^2}/c$.

## Dedução

O quadrimomento $P^\mu = (E/c, \mathbf{p})$ e o quadrivetor de onda $K^\mu = (\omega/c, \mathbf{k})$ transformam-se ambos como quadrivetores de Lorentz. Como $E = \hbar\omega$ iguala suas componentes temporais para quanta, a covariância de Lorentz em todos os referenciais inerciais exige $P^\mu = \hbar K^\mu$, fixando $\mathbf{p} = \hbar\mathbf{k}$ e $\lambda = 2\pi/k = h/p$.

Para planos cristalinos paralelos separados por $d$ a um ângulo rasante $\theta$, a reflexão no plano mais profundo acrescenta comprimento de caminho $d\sin\theta$ na entrada e $d\sin\theta$ na saída. Igualando a diferença total de caminho a $2d\sin\theta = n\lambda$, obtém-se a lei de Bragg.

## Exemplo resolvido

Elétrons são acelerados por $V = 144\,\mathrm{V}$ sobre um cristal com espaçamento entre planos $d = 0{,}204\,\mathrm{nm}$. Usando $h/\sqrt{2 m_e e} = 1{,}224\,\mathrm{nm\cdot V^{1/2}}$, determine $\lambda$ e o ângulo rasante de Bragg de primeira ordem $\theta_1$.

1. Comprimento de onda: $\lambda = 1{,}224/\sqrt{144} = 1{,}224/12 = 0{,}102\,\mathrm{nm}$. Verificação de unidades: $(\mathrm{nm\cdot V^{1/2}})/\mathrm{V^{1/2}} = \mathrm{nm}$; $144\,\mathrm{eV} \ll 511\,\mathrm{keV}$ confirma a validade não relativística.
2. Ângulo de primeira ordem ($n = 1$): $\sin\theta_1 = \lambda/(2d) = 0{,}102/0{,}408 = 0{,}25 \implies \theta_1 \approx 14{,}48^\circ$.

## Casos limites e validade

Para corpos macroscópicos ($m \sim 1\,\mathrm{kg}, v \sim 1\,\mathrm{m/s}$), $\lambda = h/(mv) \sim 10^{-34}\,\mathrm{m}$ torna a difração inobservável e restaura as trajetórias clássicas. Quando $eV$ se aproxima de $511\,\mathrm{keV}$ (microscópios eletrônicos de alta tensão), a expressão não relativística $h/\sqrt{2m_e eV}$ superestima $\lambda$ e o momento relativístico deve ser usado.

### Erro comum

Erros comuns incluem aplicar a relação do fóton sem massa $\lambda = hc/E$ a elétrons massivos ou medir o ângulo de Bragg $\theta$ a partir da normal à superfície em vez dos planos cristalinos (o que substitui $\sin\theta$ por $\cos\theta$).

## Conceitos relacionados

Esta aula se baseia no espalhamento Compton e no momento do fóton e em Coerência e interferência de dupla fenda de Young. Ela leva diretamente a pacotes de ondas gaussianos e dispersão.
