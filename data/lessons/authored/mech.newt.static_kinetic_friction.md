# Atrito seco estático e cinético

Deslize uma caixa de ferramentas pesada pelo chão de uma oficina e dois regimes físicos distintos aparecem imediatamente: é necessária uma força de limiar obstinada apenas para soltar a caixa do repouso e, uma vez que ela desliza, uma força resistiva constante ligeiramente menor se opõe ao movimento. O modelo empírico de Coulomb para o atrito seco captura ambos os regimes por meio de dois coeficientes adimensionais que multiplicam a força de contato normal. Embora asperezas microscópicas da superfície e adesão estejam por trás do fenômeno, essa lei macroscópica prevê com precisão a frenagem de veículos, os ângulos de escorregamento em rampas e as transmissões por correia.

## Definição

Considere duas superfícies sólidas secas pressionadas uma contra a outra com força normal $N \ge 0$ ($\text{N}$, dimensão $[M][L][T]^{-2}$). O coeficiente de atrito estático adimensional é $\mu_s \ge 0$ e o coeficiente de atrito cinético adimensional é $\mu_k \ge 0$, tipicamente satisfazendo $\mu_k \le \mu_s$. O atrito estático $f_s$ ajusta-se em módulo e direção para impedir o escorregamento relativo até um teto máximo:
$$0 \le f_s \le f_{s,\max} = \mu_s N.$$
Uma vez que as superfícies deslizam uma em relação à outra, o atrito cinético se opõe à velocidade relativa com módulo constante
$$f_k = \mu_k N.$$

## Limiar do atrito estático e início do escorregamento

Um objeto estacionário não experimenta automaticamente $f_s = \mu_s N$. Em vez disso, o atrito estático é igual a qualquer força tangencial necessária para manter o movimento relativo nulo, desde que essa força não exceda $\mu_s N$. Em um plano inclinado com ângulo $\theta$, o equilíbrio estático exige $f_s = mg\sin\theta \le \mu_s mg\cos\theta$, de modo que o escorregamento começa precisamente no ângulo crítico de repouso $\tan\theta_c = \mu_s$.

## Atrito cinético e aceleração de deslizamento

Uma vez que uma força aplicada excede $f_{s,\max}$ (ou o corpo já está deslizando), a força de contato passa a ser o atrito cinético $f_k = \mu_k N$ opondo-se à velocidade. Para um bloco deslizando rampa abaixo em um plano inclinado de ângulo $\theta$, a segunda lei de Newton ao longo da rampa fornece
$$a = g(\sin\theta - \mu_k\cos\theta).$$
Para um bloco puxado horizontalmente sobre um piso plano por uma força $F$ a um ângulo $\phi$ acima da horizontal, $N = mg - F\sin\phi$ e $a = (F\cos\phi - \mu_k(mg - F\sin\phi))/m$.

## Distância de frenagem e tração de dois blocos

Durante a frenagem com rodas travadas em uma estrada plana, $f_k = \mu_k mg$ produz desaceleração $a = -\mu_k g$, independente da massa do veículo, resultando em uma distância de parada $d = v_0^2/(2\mu_k g)$. Quando um bloco pequeno de massa $m_1$ repousa sobre um bloco maior $m_2$ puxado sobre um piso liso, a aceleração máxima do conjunto sem escorregamento do bloco superior é determinada pelo atrito estático entre os blocos: $a_{\max} = \mu_s g$, correspondendo a uma tração externa máxima $F_{\max} = \mu_s (m_1 + m_2)g$.

## Dedução

Considere um bloco de massa $m$ apoiado em um plano cujo ângulo de inclinação $\theta$ é lentamente aumentado. Escolhendo $+x$ rampa abaixo e $+y$ normal a ela, o equilíbrio fornece $N - mg\cos\theta = 0$ e $mg\sin\theta - f_s = 0$. Impondo o limite estático de Coulomb $f_s \le \mu_s N$, obtém-se
$$mg\sin\theta \le \mu_s mg\cos\theta \implies \tan\theta \le \mu_s.$$
Assim, o escorregamento inicia em $\theta_c = \arctan(\mu_s)$, independente de $m$ e $g$. Uma vez iniciado o deslizamento rampa abaixo, $f_s$ é substituído por $f_k = \mu_k N = \mu_k mg\cos\theta$ apontando rampa acima, resultando em $m a = mg\sin\theta - \mu_k mg\cos\theta$, logo $a = g(\sin\theta - \mu_k\cos\theta)$.

## Exemplo resolvido

Um engradado de aço de massa $m = 10\text{ kg}$ repousa sobre um piso plano de concreto ($g = 10\text{ m/s}^2$) com $\mu_s = 0,5$ e $\mu_k = 0,3$. Aplica-se um empurrão horizontal de $F = 60\text{ N}$. Determine se o engradado se move e encontre sua aceleração.

Primeiro calcule a força normal no piso plano: $N = mg = (10\text{ kg})(10\text{ m/s}^2) = 100\text{ N}$. O atrito estático máximo é $f_{s,\max} = \mu_s N = 0,5(100\text{ N}) = 50\text{ N}$. Como $F = 60\text{ N} > 50\text{ N}$, o atrito estático é superado e o engradado acelera. Uma vez em movimento, o atrito cinético atua com módulo $f_k = \mu_k N = 0,3(100\text{ N}) = 30\text{ N}$. A segunda lei de Newton fornece
$$a = \frac{F - f_k}{m} = \frac{60 - 30}{10} = 3\text{ m/s}^2.$$
Verificação dimensional: $\mu_k$ é adimensional, então $f_k$ está em newtons e $(F - f_k)/m$ tem unidades $\text{m/s}^2$.

## Casos limites e validade

Fazendo $\mu_s = \mu_k = 0$, recupera-se o movimento sem atrito ($a = F/m$ em um piso plano e $a = g\sin\theta$ em uma rampa). Se $F \le f_{s,\max}$ (por exemplo, $F = 40\text{ N}$ no exemplo acima), o engradado permanece em repouso com $a = 0$ e atrito estático real $f_s = 40\text{ N}$, não $50\text{ N}$. O modelo de Coulomb é uma aproximação empírica: ele despreza a deformação aparente da área de contato em polímeros macios, o enfraquecimento por velocidade em altas velocidades e a lubrificação hidrodinâmica.

### Erro comum

Os estudantes rotineiramente substituem $f_s = \mu_s N$ automaticamente mesmo quando a força aplicada é menor que $\mu_s N$, prevendo que o atrito acelera um bloco estacionário para trás! Sempre teste primeiro $F_{\text{aplicada}} \le \mu_s N$: se verdadeiro, $a = 0$ e $f_s = F_{\text{aplicada}}$.

## Conceitos relacionados

Esta aula se baseia em Diagramas de corpo livre e decomposição de forças. Ela se conecta a Arrasto de fluido linear e quadrático, Rotação de corpo rígido e rolamento sem deslizamento e Trabalho mecânico e o teorema trabalho-energia.
