# Rotação de corpo rígido e rolamento sem deslizamento

Coloque uma esfera maciça, um cilindro maciço e um aro oco para descer a mesma rampa a partir do repouso: a esfera maciça sempre vence, independentemente da massa ou do raio! O rolamento sem deslizamento acopla a translação do centro de massa à rotação em torno dele, dividindo a energia potencial gravitacional entre energia cinética de translação e de rotação. Objetos que concentram mais massa perto do centro (fator de forma adimensional menor $\beta = I_{\text{cm}}/(MR^2)$) destinam uma parcela maior da energia à velocidade de avanço e aceleram mais rápido.

## Definição

Considere um corpo rígido simétrico de massa $M > 0$ ($\text{kg}$), raio externo $R > 0$ ($\text{m}$) e momento de inércia em relação ao centro de massa $I_{\text{cm}} = \beta M R^2$ (fator de forma adimensional $\beta$: $2/5$ para esfera maciça, $1/2$ para cilindro maciço, $2/3$ para esfera oca, 1 para aro). A dinâmica rotacional em torno de eixo fixo obedece a $\tau_{\text{net}} = I\alpha$ ($\alpha$ em $\text{rad/s}^2$). O rolamento sem deslizamento exige velocidade instantânea nula no ponto de contato com o solo:
$$v_{\text{cm}} = R\omega, \qquad a_{\text{cm}} = R\alpha.$$

## Dinâmica rotacional em torno de eixo fixo e aceleração angular

Para uma polia ou volante de inércia $I$ e raio $R$ girado por uma força tangencial $F$ (ou peso suspenso $m$), $\tau_{\text{net}} = I\alpha$. Se uma massa suspensa $m$ desenrola um fio de massa desprezível de um volante de inércia $I$, combinando $mg - T = ma$, $TR = I\alpha$ e $a = R\alpha$ obtém-se $a = mg/(m + I/R^2)$.

## Partição de energia no movimento de rolamento puro

A energia cinética total de um corpo que rola é a soma das parcelas de translação e de rotação:
$$K = \frac{1}{2}M v_{\text{cm}}^2 + \frac{1}{2}I_{\text{cm}}\omega^2 = \frac{1}{2}M(1 + \beta)v_{\text{cm}}^2.$$
Rolar descendo uma altura vertical $h$ a partir do repouso sem deslizar fornece velocidade final $v_{\text{cm}} = \sqrt{\frac{2gh}{1 + \beta}}$, estritamente menor que a de um bloco deslizando sem atrito ($\sqrt{2gh}$).

## Rolamento em plano inclinado e limiar de atrito estático

Em um plano inclinado de ângulo $\theta$, o atrito estático $f_s$ aponta para cima ao longo da rampa para fornecer o torque que gira a roda para a frente, mas realiza trabalho nulo porque o ponto de contato está instantaneamente em repouso. As leis de Newton para translação e rotação fornecem
$$a_{\text{cm}} = \frac{g\sin\theta}{1 + \beta}, \qquad f_s = \frac{\beta}{1 + \beta}M g\sin\theta.$$
O rolamento puro sem deslizamento só se mantém se $f_s \le \mu_s Mg\cos\theta$, isto é, $\mu_s \ge \frac{\beta}{1 + \beta}\tan\theta$.

## Dedução

Para um corpo redondo rolando por uma rampa de ângulo $\theta$ ($+x$ rampa abaixo, $\alpha > 0$ no sentido horário), escreva as equações de movimento de translação e de rotação em relação ao centro de massa:
$$M g\sin\theta - f_s = M a_{\text{cm}}, \qquad f_s R = I_{\text{cm}}\alpha = (\beta M R^2)\frac{a_{\text{cm}}}{R} = \beta M R a_{\text{cm}}.$$
Dividindo a equação do torque por $R$ obtém-se $f_s = \beta M a_{\text{cm}}$. Substituindo na equação da força resulta $M g\sin\theta = M(1 + \beta)a_{\text{cm}}$, logo $a_{\text{cm}} = g\sin\theta/(1 + \beta)$ e $f_s = (\beta/(1 + \beta))M g\sin\theta$.

## Exemplo resolvido

Um cilindro maciço uniforme ($\beta = 1/2$, $M = 6\text{ kg}$, $R = 0.2\text{ m}$) rola sem deslizar a partir do repouso por uma rampa inclinada com $\sin\theta = 3/5$ ($g = 10\text{ m/s}^2$) ao longo de uma queda de altura vertical $h = 3\text{ m}$. Determine $a_{\text{cm}}$, o atrito estático necessário $f_s$ e a velocidade na base $v_{\text{cm}}$.

Calcule a aceleração rampa abaixo:
$$a_{\text{cm}} = \frac{g\sin\theta}{1 + 1/2} = \frac{10(3/5)}{3/2} = \frac{6}{1.5} = 4\text{ m/s}^2.$$
Calcule o atrito estático: $f_s = \frac{1/2}{3/2}M g\sin\theta = \frac{1}{3}(6)(10)(3/5) = 12\text{ N}$. Calcule a velocidade na base por conservação de energia:
$$v_{\text{cm}} = \sqrt{\frac{2gh}{1 + 1/2}} = \sqrt{\frac{2(10)(3)}{1.5}} = \sqrt{40} \approx 6.32\text{ m/s}.$$
Verificação: o comprimento da rampa é $L = h/\sin\theta = 5\text{ m}$, logo $v^2 = 2 a_{\text{cm}} L = 2(4)(5) = 40\text{ m}^2/\text{s}^2$.

## Casos limites e validade

Quando $\beta \to 0$ (toda a massa concentrada no centro), $a_{\text{cm}} \to g\sin\theta$, $f_s \to 0$ e $v_{\text{cm}} \to \sqrt{2gh}$, recuperando o deslizamento sem atrito. Para um aro fino ($\beta = 1$), $a_{\text{cm}} = \frac{1}{2}g\sin\theta$ e a energia cinética se divide 50/50 entre translação e rotação. Se $\mu_s < \frac{\beta}{1+\beta}\tan\theta$, a roda desliza, $v_{\text{cm}} \neq R\omega$ e o atrito cinético $f_k = \mu_k Mg\cos\theta$ dissipa energia mecânica.

### Erro comum

Estudantes frequentemente fazem $f_s = \mu_s Mg\cos\theta$ ao calcular a aceleração de rolamento rampa abaixo. O atrito estático se ajusta ao valor $\frac{\beta}{1+\beta}Mg\sin\theta$ necessário para o rolamento puro; ele atinge $\mu_s Mg\cos\theta$ apenas no exato limiar de deslizamento.

## Conceitos relacionados

Esta aula se apoia em Momento de inércia e teorema dos eixos paralelos e Conservação da energia mecânica e pontos de retorno. Ela prepara Tensor de inércia e eixos principais e Equações de Euler para a dinâmica de corpos rígidos.
