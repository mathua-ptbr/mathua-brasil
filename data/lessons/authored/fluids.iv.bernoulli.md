# Equação de Bernoulli ao longo de linhas de corrente

Para escoamento permanente, incompressível e sem viscosidade com forças de corpo conservativas, a equação de Euler integra-se ao longo de uma linha de corrente resultando na equação de Bernoulli: as energias de pressão, cinética e potencial gravitacional por unidade de volume somam-se a uma constante. A restrição a uma única linha de corrente é importante quando o escoamento é rotacional, pois a constante pode diferir entre linhas de corrente. A equação de Bernoulli explica as quedas de pressão em Venturis, a velocidade de efusão de Torricelli e as sondas de Pitot, e estabelece o balanço de energia que as perdas viscosas reduzem.

## Equação de Bernoulli entre duas seções

Ao longo de uma linha de corrente em escoamento permanente, incompressível e sem viscosidade,
$$p_1 + \frac{1}{2}\rho v_1^2 + \rho g z_1 = p_2 + \frac{1}{2}\rho v_2^2 + \rho g z_2.$$
Resolvendo para a pressão a jusante, obtém-se $p_2 = p_1 + \frac{1}{2}\rho(v_1^2 - v_2^2) - \rho g(z_2 - z_1)$. Com densidade da água $1000\text{ kg/m}^3$, $p_1 = 300\text{ kPa}$, $v_1 = 2\text{ m/s}$, $v_2 = 6\text{ m/s}$ e $z_2 - z_1 = 5\text{ m}$, $p_2 = 300 + (500(4-36) - 1000(9,81)(5))/1000 = 300 - 16 - 49,05 = 234,95\text{ kPa}$. Tanto o escoamento mais rápido quanto a elevação maior reduzem a pressão.

## Velocidade de efusão de Torricelli e vazão

Para um tanque grande com superfície livre a uma altura $h$ acima de um pequeno orifício, Bernoulli entre a superfície e o jato fornece a velocidade de efusão $v = \sqrt{2gh}$. Incluindo um coeficiente de descarga $C_d$ para levar em conta a veia contraída e as perdas viscosas, a vazão é $Q = C_d A\sqrt{2gh}$ com $A = \pi d^2/4$. Com diâmetro do orifício $d = 10\text{ cm} = 0,10\text{ m}$, profundidade $h = 2,0\text{ m}$ e $C_d = 0,60$, $A = 7,854\times10^{-3}\text{ m}^2$, $\sqrt{2gh} = 6,264\text{ m/s}$ e
$$Q = 0,60(7,854\times10^{-3})(6,264) = 2,95\times10^{-2}\text{ m}^3/\text{s} = 29,52\text{ L/s}.$$
Assume-se que o tanque é grande, de modo que a velocidade na superfície é desprezível e a pressão em ambas as superfícies livres é a atmosférica.

## Vazão em medidor Venturi

Um medidor Venturi estreita um tubo do diâmetro de entrada $d_1$ até o diâmetro da garganta $d_2$. Bernoulli entre a entrada e a garganta, juntamente com a continuidade, fornece a vazão volumétrica ideal
$$Q = A_2\sqrt{\frac{2\Delta p}{\rho(1-(A_2/A_1)^2)}},\qquad A_i = \frac{\pi d_i^2}{4}.$$
Com $d_1 = 100\text{ mm}$, $d_2 = 50\text{ mm}$, $\Delta p = 20\text{ kPa}$ e densidade da água $1000\text{ kg/m}^3$, a razão de áreas é $A_2/A_1 = (50/100)^2 = 0,25$ e $A_2 = 1,963\times10^{-3}\text{ m}^2$. A vazão ideal é $12,83\text{ L/s}$. Um medidor real aplica um coeficiente de descarga menor que um devido às perdas viscosas e aos perfis não uniformes.

## Definições e equações governantes

Para escoamento permanente sem viscosidade com força de corpo conservativa por unidade de massa $\mathbf{b} = -\nabla\Phi_g$, a equação de Euler ao longo de uma linha de corrente é $\rho u\,du/ds = -dp/ds - \rho g\,dz/ds$. Dividindo por $\rho$ e integrando ao longo da linha de corrente para densidade constante, obtém-se $\frac{1}{2}u^2 + p/\rho + gz = \text{constante}$ nessa linha de corrente. Multiplicando por $\rho$, obtém-se a forma de pressão familiar. A equação exige escoamento permanente, incompressibilidade, ausência de viscosidade, forças de corpo conservativas e integração ao longo de uma linha de corrente. Em escoamento irrotacional, a constante de Bernoulli é uniforme em todo o campo de escoamento, o que permite relacionar condições em linhas de corrente diferentes. Para um tanque grande e aberto com superfície em repouso a uma altura $h$ acima de um orifício, a superfície tem $v \approx 0$, $p = p_{\mathrm{atm}}$ e elevação $z = h$, enquanto o jato sai em $z = 0$, onde a pressão é igual à atmosférica fora do jato; o cancelamento fornece $\frac{1}{2}v^2 = gh$, logo $v = \sqrt{2gh}$. Para um Venturi, aplicando Bernoulli entre a entrada e a garganta e substituindo a continuidade $A_1v_1 = A_2v_2$, elimina-se a velocidade de entrada e obtém-se a fórmula com raiz quadrada para $Q$.

## Dedução

Derive Bernoulli ao longo da linha de corrente: $\rho u\,du/ds + dp/ds + \rho g\,dz/ds = 0$. Comparando com a equação de Euler tangencial ao longo de uma linha de corrente, $\rho u\,du/ds = -dp/ds - \rho g\,dz/ds$, verifica-se que o lado esquerdo é identicamente nulo, de modo que a soma é constante. Para o escoamento de Torricelli, tome a seção 1 na superfície livre e a seção 2 na saída do orifício. Com $v_1 \approx 0$, $p_1 = p_2 = p_{\mathrm{atm}}$ e $z_1 - z_2 = h$, a equação reduz-se a $\rho gh = \frac{1}{2}\rho v_2^2$, fornecendo $v_2 = \sqrt{2gh}$. Multiplique pela área $A = \pi d^2/4$ e pelo coeficiente de descarga $C_d$ para levar em conta a área contraída do jato e as perdas. Para um Venturi, escreva $p_1 - p_2 = \frac{1}{2}\rho(v_2^2 - v_1^2)$ e use $v_1 = (A_2/A_1)v_2$; fatorando $v_2^2[1 - (A_2/A_1)^2]$ e resolvendo, obtém-se o $Q = A_2v_2$ indicado.

## Exemplo resolvido

Água de densidade $1000\text{ kg/m}^3$ escoa ao longo de uma linha de corrente de $300\text{ kPa}$ a $2\text{ m/s}$ para $6\text{ m/s}$ e $5\text{ m}$ mais alto. Determine a pressão a jusante, depois determine a vazão de Torricelli por um orifício de $10\text{ cm}$ a $2\text{ m}$ de profundidade com $C_d = 0,60$, e a vazão em Venturi para $d_1 = 100\text{ mm}$, $d_2 = 50\text{ mm}$ e $\Delta p = 20\text{ kPa}$.
1. Pressão a jusante: $p_2 = 300 + [500(4-36) - 1000(9,81)(5)]/1000 = 234,95\text{ kPa}$.
2. Área do orifício: $A = \pi(0,10)^2/4 = 7,854\times10^{-3}\text{ m}^2$; velocidade do jato $\sqrt{2(9,81)(2)} = 6,264\text{ m/s}$.
3. Vazão pelo orifício: $Q = 0,60 A (6,264) = 2,952\times10^{-2}\text{ m}^3/\text{s} = 29,52\text{ L/s}$.
4. Venturi: razão de áreas 0,25, $A_2 = 1,963\times10^{-3}\text{ m}^2$; $Q = A_2\sqrt{2(20000)/(1000(1-0,25^2))} = 28,72\text{ L/s}$.
Todos os cálculos assumem perfis uniformes e ausência de perdas viscosas, exceto pelo coeficiente de descarga indicado.

## Contraexemplo

Um estudante aplica uma única constante de Bernoulli em toda a seção transversal de um tubo com escoamento rotacional plenamente desenvolvido e perfil de velocidade não uniforme, prevendo uma distribuição de pressão que contradiz a pressão medida na parede. Em escoamento rotacional, a constante de Bernoulli varia entre linhas de corrente, de modo que comparar linhas de corrente muito distantes com uma única constante é inválido. Outro contraexemplo é aplicar Bernoulli através de um ressalto hidráulico ou de uma expansão súbita: a energia mecânica é dissipada em turbulência e a relação ideal superestima a pressão a jusante. A equação descreve a mecânica reversível ao longo de linhas de corrente, não escoamentos internos com perdas.

## Erro comum

Esquecer que a constante de Bernoulli é constante ao longo de uma linha de corrente, e não entre pontos arbitrários em escoamento rotacional, leva a comparações incorretas entre linhas de corrente. Misturar pressões manométrica e absoluta ou omitir o fator de densidade no termo dinâmico causa inconsistência de unidades: $\frac{1}{2}\rho v^2$ tem unidades de pressão, enquanto $\frac{1}{2}v^2$ não tem. Nas fórmulas de Venturi, usar a razão de diâmetros em vez da razão de áreas em $(A_2/A_1)^2$ fornece o denominador errado, e omitir a raiz quadrada perde o acoplamento quadrático entre velocidade e pressão.

## Conceitos relacionados

Esta aula baseia-se nas equações de Euler e na equação da continuidade para a conservação de massa. Ela fornece a base para o escoamento potencial, o teorema da sustentação de Kutta-Joukowski e os dispositivos de medição de vazão.
