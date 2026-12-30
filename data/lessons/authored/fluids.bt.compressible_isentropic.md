# Dinâmica de gases compressíveis e velocidade do som

Quando as velocidades de escoamento se aproximam de uma fração substancial da velocidade do som, as variações de densidade não podem ser desprezadas e o fluido deve ser tratado como compressível. Para um gás ideal submetido a transformações adiabáticas reversíveis, as relações isentrópicas conectam pressão, densidade e temperatura, e a velocidade do som decorre do módulo de compressibilidade isentrópico. A temperatura e a pressão de estagnação quantificam quanto de entalpia e pressão são convertidos quando um gás em movimento é levado ao repouso de forma isentrópica, formando a base para a análise de bocais, difusores e aerodinâmica.

## Velocidade do som em um gás ideal

Pequenas perturbações de pressão em um gás ideal se propagam à velocidade local do som
$$c = \sqrt{\gamma R T},$$
em que $\gamma$ é a razão entre os calores específicos, $R$ a constante específica do gás e $T$ a temperatura absoluta. Para o ar a $T = 300\text{ K}$ com $\gamma = 1.4$ e $R = 287\text{ J/(kg K)}$, $c = \sqrt{1.4(287)(300)} = 347.19\text{ m/s}$. A atmosfera padrão próxima ao nível do mar fornece cerca de $343\text{ m/s}$ a $15\,^\circ\text{C}$, próximo dessa estimativa a 300 K. A velocidade é independente da pressão e da densidade porque seus efeitos se cancelam na derivada isentrópica $c^2 = (\partial p/\partial\rho)_s = \gamma p/\rho = \gamma RT$.

## Temperatura de estagnação isentrópica

Levar um escoamento permanente de gás ao repouso de forma adiabática e reversível eleva sua temperatura de acordo com
$$T_0 = T\left(1 + \frac{\gamma - 1}{2}M^2\right).$$
Para o ar a $T = 300\text{ K}$, $M = 0.60$ e $\gamma = 1.4$, o fator é $1 + 0.2(0.36) = 1.072$, logo $T_0 = 300(1.072) = 321.60\text{ K}$. A temperatura de estagnação é a temperatura medida em um ponto onde a velocidade é levada a zero sem transferência de calor ou trabalho de eixo; ela representa a entalpia total dividida pelo calor específico. A Mach 0.3 a elevação é de apenas cerca de $1.8\%$, enquanto a Mach 2 é de $80\%$, razão pela qual a superfície de aeronaves de alta velocidade e as entradas de motores experimentam aquecimento aerodinâmico significativo.

## Pressão de estagnação isentrópica

Se a desaceleração até a estagnação também for isentrópica, a pressão se eleva de acordo com
$$p_0 = p\left(1 + \frac{\gamma - 1}{2}M^2\right)^{\gamma/(\gamma-1)}.$$
Com ar a $p = 100\text{ kPa}$, $M = 0.60$ e $\gamma = 1.4$, o colchete é 1.072 e o expoente é 3.5, resultando em $p_0 = 100(1.072)^{3.5} = 127.55\text{ kPa}$. A pressão de estagnação é uma medida da pressão total disponível em uma desaceleração isentrópica. Em uma desaceleração adiabática real a temperatura de estagnação é conservada, mas a dissipação viscosa e as ondas de choque reduzem a pressão de estagnação, de modo que a perda de pressão de estagnação é usada para quantificar a irreversibilidade em dutos e componentes de motores.

## Definições e equações governantes

Para um gás ideal caloricamente perfeito, a equação de estado é $p = \rho R T$ e a energia interna é $e = c_v T$ com $c_v = R/(\gamma-1)$ e $c_p = \gamma R/(\gamma-1)$. Um processo isentrópico satisfaz $ds = c_p\,dT/T - R\,dp/p = 0$, que se integra a $p/\rho^\gamma = \text{constante}$ e $T/\rho^{\gamma-1} = \text{constante}$. A velocidade do som é definida como $c^2 = (\partial p/\partial \rho)_s$ porque as perturbações acústicas se propagam isentropicamente em primeira ordem. Derivando $p = K\rho^\gamma$ a entropia constante obtém-se $dp/d\rho = \gamma p/\rho = \gamma RT$. Para escoamento permanente adiabático sem trabalho de eixo, a equação de energia afirma que a entalpia total $h + \frac{1}{2}u^2 = h_0$ é constante. Com $h = c_p T$ e número de Mach $M = u/c = u/\sqrt{\gamma RT}$, divida por $c_p T$: $T_0/T = 1 + u^2/(2c_p T) = 1 + (\gamma R T M^2)/(2 c_p T) = 1 + \frac{\gamma-1}{2}M^2$. Se o escoamento é levado ao repouso isentropicamente, a relação isentrópica $p_0/p = (T_0/T)^{\gamma/(\gamma-1)}$ fornece a fórmula da pressão de estagnação. A densidade de estagnação segue de forma análoga como $\rho_0/\rho = (T_0/T)^{1/(\gamma-1)}$. Através de uma onda de choque normal o escoamento é adiabático, então $T_0$ é constante, mas a entropia aumenta, logo $p_0$ diminui; a perda de pressão de estagnação através de um choque é uma medida padrão da intensidade do choque.

## Dedução

Comece com a relação isentrópica na forma diferencial $dp = c^2 d\rho$ com $c^2 = (\partial p/\partial \rho)_s$. Para um gás ideal a entropia constante, $p = K\rho^\gamma$, logo $dp/d\rho = \gamma K\rho^{\gamma-1} = \gamma p/\rho$. Substituindo $p = \rho RT$ obtém-se $c^2 = \gamma RT$. Para a temperatura de estagnação, tome a equação de energia permanente ao longo de uma linha de corrente sem calor ou trabalho: $c_p T + \frac{1}{2}u^2 = c_p T_0$. Divida por $c_p T$ e escreva $u^2 = M^2 c^2 = M^2\gamma RT$; então $u^2/(2c_p T) = M^2\gamma R/(2c_p) = M^2(\gamma-1)/2$ porque $c_p = \gamma R/(\gamma-1)$. Isso fornece $T_0/T = 1 + (\gamma-1)M^2/2$. Para estagnação isentrópica, eleve a razão de temperaturas à potência $\gamma/(\gamma-1)$ usando $p \propto T^{\gamma/(\gamma-1)}$ para obter $p_0/p$. Numericamente, para $M = 0.6$ e $\gamma = 1.4$, o colchete é 1.072; $1.072^{3.5} = 1.2755$, resultando em $p_0 = 127.55\text{ kPa}$ a partir de $100\text{ kPa}$.

## Exemplo resolvido

O ar tem $\gamma = 1.4$ e $R = 287\text{ J/(kg K)}$. Encontre a velocidade do som a $300\text{ K}$. Para $M = 0.60$ e $T$ estática $= 300\text{ K}$, $p = 100\text{ kPa}$, encontre a temperatura de estagnação e a pressão de estagnação.
1. Velocidade do som: $c = \sqrt{1.4(287)(300)} = 347.19\text{ m/s}$.
2. Razão de temperaturas: $T_0/T = 1 + 0.2(0.6)^2 = 1.072$, logo $T_0 = 321.60\text{ K}$.
3. Razão de pressões: $p_0/p = 1.072^{3.5} = 1.2755$, logo $p_0 = 127.55\text{ kPa}$.
4. Verificação da velocidade do escoamento: $U = M c = 0.6(347.19) = 208.31\text{ m/s}$.
A elevação de temperatura é de 21.6 K, correspondendo à energia cinética por unidade de massa $\frac{1}{2}U^2$ convertida em entalpia.

## Contraexemplo

Um estudante aplica Bernoulli incompressível $p + \frac{1}{2}\rho U^2 = p_0$ a Mach 0.8 no ar e prevê elevação da pressão de estagnação de $100\text{ kPa}$ para cerca de $100 + \frac{1}{2}(1.2)(278)^2 \approx 146\text{{ kPa}}$. Na realidade o gás se comprime, aquece substancialmente e a pressão de estagnação isentrópica é cerca de $152\text{{ kPa}}$; mais importante ainda, a densidade não é constante, então Bernoulli incompressível subestima a temperatura e ignora a variação de densidade em um bocal. A Mach 2 o erro se torna grande: a fórmula incompressível prevê elevação de pressão sem limite, enquanto o valor real é $p_0/p = (1+0.5(2)^2)^{3.5} = 7.824$ e a razão de temperaturas é 3. Usar relações incompressíveis para escoamento subsônico alto e supersônico é o contraexemplo.

## Erro comum

Usar temperatura em graus Celsius em $c = \sqrt{\gamma RT}$ ou na fórmula do número de Mach fornece resultados sem sentido ou não positivos; $T$ deve estar em kelvin absoluto. Confundir o expoente $\gamma/(\gamma-1)$ com $(\gamma-1)/\gamma$ troca as relações de temperatura e pressão. Omitir o fator $\frac{1}{2}$ em $(\gamma-1)M^2/2$ dobra a elevação prevista da temperatura de estagnação. Por fim, supor que a pressão de estagnação é conservada através de uma onda de choque normal ignora o aumento de entropia que reduz a pressão total, ainda que a temperatura de estagnação permaneça constante.

## Conceitos relacionados

Esta aula se baseia nas equações de Euler e em Processos adiabáticos e relações politrópicas. Ela fornece a base para ondas de choque normais, escoamento compressível em bocais e aquecimento aerodinâmico.
