# Solução de similaridade de Blasius para placa plana

A solução de Blasius é a solução de similaridade exata das equações da camada limite laminar para escoamento permanente incompressível sobre uma placa plana com gradiente de pressão nulo. Ela reduz as equações diferenciais parciais bidimensionais a uma única equação diferencial ordinária não linear na variável de similaridade $\eta$, sem que reste escala de comprimento a não ser pela combinação $y\sqrt{U/(\nu x)}$. Suas constantes numéricas fornecem a espessura da camada limite, a tensão de cisalhamento na parede e o arrasto total em uma placa finita. A solução supõe propriedades constantes, gradiente de pressão nulo e bordo de ataque afiado.

## Variável de similaridade de Blasius

A variável de similaridade que colapsa os perfis de velocidade em diferentes estações ao longo do escoamento é
$$\eta = y\sqrt{\frac{U}{\nu x}}.$$
Para um escoamento semelhante ao ar com $U = 5,0\text{ m/s}$, $x = 0,20\text{ m}$, $y = 2,0\text{ mm}$ e $\nu = 15\text{ mm}^2/\text{s} = 15\times10^{-6}\text{ m}^2/\text{s}$, temos $\nu x = 3,0\times10^{-6}\text{ m}^2/\text{s}$, logo $U/(\nu x) = 1,667\times10^6\text{ m}^{-2}$ e $\sqrt{U/(\nu x)} = 1291\text{ m}^{-1}$. Assim, $\eta = 0,002(1291) = 2,58$. A uma altura física fixa $y$, $\eta$ diminui ao longo do escoamento porque a camada limite se espessa, de modo que o mesmo $y$ amostra uma fração menor da espessura da camada limite mais adiante.

## Tensão de cisalhamento na parede a partir da solução de Blasius

Na parede, a função de similaridade tem segunda derivada constante $f''(0) = 0,332$, o que fornece a tensão de cisalhamento local na parede
$$\tau_w = \frac{0,332\,\rho U^2}{\sqrt{Re_x}}.$$
Para ar com $\rho = 1,2\text{ kg/m}^3$, $U = 5,0\text{ m/s}$, $x = 0,20\text{ m}$ e $\nu = 15\text{ mm}^2/\text{s}$, temos $Re_x = Ux/\nu = 5,0(0,20)/(15\times10^{-6}) = 6,667\times10^4$ e $\sqrt{Re_x} = 258,2$. Então $\tau_w = 0,332(1,2)(25)/258,2 = 0,0386\text{ Pa}$. Essa tensão de cisalhamento local é máxima no bordo de ataque, onde a camada limite é mais fina, e diminui como $x^{-1/2}$ ao longo de uma placa plana laminar.

## Arrasto laminar em placa plana

Integrando a tensão de cisalhamento local na parede sobre ambos os lados de uma placa plana de comprimento $L$ e largura unitária, obtém-se o arrasto laminar total
$$F_D' = 0,664\,\rho U^2 L\,/\sqrt{Re_L}.$$
Para ar com $\rho = 1,2\text{ kg/m}^3$, $U = 5,0\text{ m/s}$, $L = 0,50\text{ m}$ e $\nu = 15\text{ mm}^2/\text{s}$, temos $Re_L = UL/\nu = 1,667\times10^5$ e $\sqrt{Re_L} = 408,2$. Então $F_D' = 0,664(1,2)(25)(0,50)/408,2 = 0,0244\text{ N/m}$. O coeficiente de arrasto médio sobre a placa é $C_D = 1,328/\sqrt{Re_L}$, o dobro do $C_f$ local no bordo de fuga, porque o cisalhamento é maior a montante; ambos supõem escoamento laminar desde o bordo de ataque.

## Definições e equações governantes

As equações da camada limite laminar, permanente e incompressível sobre uma placa plana com gradiente de pressão nulo são $\partial_x u + \partial_y v = 0$ e $u\partial_x u + v\partial_y u = \nu\partial_{yy}u$, com condições de contorno $u(x,0) = 0$, $v(x,0) = 0$ e $u(x,\infty) = U$. Blasius introduziu a função corrente $\psi = \sqrt{\nu U x}f(\eta)$ com variável de similaridade $\eta = y\sqrt{U/(\nu x)}$. Então $u = \partial\psi/\partial y = Uf'(\eta)$ e $v = -\partial\psi/\partial x = \frac{1}{2}\sqrt{\nu U/x}(\eta f' - f)$. Substituindo na equação da quantidade de movimento, obtém-se a equação diferencial ordinária de Blasius $f''' + \frac{1}{2}ff'' = 0$ com condições de contorno $f(0) = 0$, $f'(0) = 0$ e $f'(\infty) = 1$. Essa EDO não tem solução elementar em forma fechada e é resolvida numericamente por tiro; a curvatura na parede é $f''(0) = 0,332057$. A tensão de cisalhamento na parede decorre de $\tau_w = \mu(\partial u/\partial y)_{y=0} = \mu U\sqrt{U/(\nu x)}f''(0) = 0,332\rho U^2/\sqrt{Re_x}$. A espessura de deslocamento é $\delta^* = 1,7208\,x/\sqrt{Re_x}$ e a espessura de quantidade de movimento é $\theta = 0,664\,x/\sqrt{Re_x}$. Como $\tau_w \propto x^{-1/2}$, integrando de 0 a $L$ e multiplicando pelos dois lados, obtém-se $F_D' = 2\int_0^L \tau_w\,dx = 1,328\rho U^2 L/\sqrt{Re_L}$; para um lado o fator é 0,664 e para dois lados é 1,328. A fórmula citada acima com 0,664 é para um lado; os problemas devem indicar os lados explicitamente.

## Dedução

Substitua a hipótese de Blasius nas equações da camada limite. Derivando $\eta = y\sqrt{U/(\nu x)}$, obtém-se $\partial\eta/\partial y = \sqrt{U/(\nu x)}$ e $\partial\eta/\partial x = -\eta/(2x)$. A partir de $\psi = \sqrt{\nu U x}f(\eta)$, calcule $u = \psi_y = Uf'(\eta)$ e $v = -\psi_x = \frac{1}{2}\sqrt{\nu U/x}(\eta f' - f)$. Então $u_x = U f''\eta_x = -\frac{U}{2x}\eta f''$, $u_y = U f''\sqrt{U/(\nu x)}$, e $v u_y = \frac{1}{2}\sqrt{\nu U/x}(\eta f' - f) U f'' \sqrt{U/(\nu x)} = \frac{U^2}{2x}f''(\eta f' - f)$. Somando $u u_x + v u_y$, obtém-se $-\frac{U^2}{2x}\eta f'f'' + \frac{U^2}{2x}f''(\eta f' - f) = -\frac{U^2}{2x}ff''$. O termo viscoso é $\nu u_{yy} = \nu U f''' (U/(\nu x)) = \frac{U^2}{x}f'''$. Igualando, obtém-se $f''' + \frac{1}{2}ff'' = 0$. A condição de contorno $u/U = f'(\eta) = 1$ no infinito e $f'(0) = 0$ corresponde à condição de não escorregamento em $y=0$. Numericamente, $f''(0) = 0,332057$ fornece o atrito superficial e a integração da tensão de cisalhamento na parede fornece o arrasto da placa.

## Exemplo resolvido

Ar com $\rho = 1,2\text{ kg/m}^3$ e $\nu = 15\text{ mm}^2/\text{s}$ escoa a $5,0\text{ m/s}$ sobre uma placa plana. Em $x = 0,20\text{ m}$ e $y = 2,0\text{ mm}$, determine a variável de similaridade de Blasius, a tensão de cisalhamento na parede e o arrasto por unidade de largura para uma placa de $0,50\text{ m}$ (um lado).
1. Número de Reynolds em 0,2 m: $Re_x = 5,0(0,20)/(15\times10^{-6}) = 6,667\times10^4$.
2. Variável de similaridade: $\eta = y\sqrt{U/(\nu x)} = 0,002\sqrt{5,0/(15\times10^{-6}\times0,20)} = 2,582$.
3. Tensão de cisalhamento na parede: $\tau_w = 0,332(1,2)(25)/\sqrt{6,667\times10^4} = 0,0386\text{ Pa}$.
4. Arrasto da placa por largura: $Re_L = 5,0(0,50)/(15\times10^{-6}) = 1,667\times10^5$, $F_D' = 0,664(1,2)(25)(0,50)/\sqrt{1,667\times10^5} = 0,0244\text{ N/m}$.
O cálculo supõe escoamento laminar desde o bordo de ataque ao longo de toda a placa.

## Contraexemplo

Um estudante aplica a fórmula da camada limite de Blasius a um escoamento atrás de um obstáculo de rugosidade que provocou a transição para a turbulência em $x = 0,05\text{ m}$ e prevê que a tensão de cisalhamento na parede diminui como $x^{-1/2}$ no restante da placa. Na região turbulenta, a tensão de cisalhamento na parede é maior e diminui aproximadamente como $x^{-1/5}$ para uma placa plana, e a camada limite é mais espessa; usar correlações laminares de Blasius subestima o arrasto. Por outro lado, em números de Reynolds muito baixos $Re_x \lesssim 1$, a espessura da camada limite prevista por $\delta \sim 5x/\sqrt{Re_x}$ torna-se comparável a $x$ ou maior, violando a hipótese de camada delgada e exigindo as equações completas de Stokes ou de Oseen. A solução de Blasius requer tanto escoamento laminar quanto número de Reynolds suficientemente alto para a teoria da camada limite.

## Erro comum

Misturar a tensão de cisalhamento na parede dependente da densidade $\tau_w = 0,332\rho U^2/\sqrt{Re_x}$ com o atrito superficial cinemático ou omitir $\rho$ produz dimensões erradas. Usar o diâmetro ou a largura da placa no lugar da distância ao longo do escoamento $x$, ou converter milímetros incorretamente, corrompe o número de Reynolds e, portanto, os fatores de raiz quadrada. Para o arrasto total, esquecer o fator dois para ambos os lados de uma placa delgada ou usar a tensão de cisalhamento local no bordo de fuga em vez de integrar sobre a placa subestima o arrasto por fatores de dois. Por fim, aplicar os resultados de Blasius a um escoamento com gradiente de pressão ignora o termo de pressão que provoca a separação.

## Conceitos relacionados

Esta aula baseia-se na aproximação da camada limite de Prandtl e em soluções de similaridade de equações diferenciais ordinárias. Ela fornece a base para o arrasto laminar em placa plana, a separação da camada limite e as correlações para a camada limite turbulenta.
