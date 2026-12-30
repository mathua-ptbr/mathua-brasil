# Aproximação da camada limite de Prandtl

Próximo a uma parede sólida forma-se uma camada limite viscosa, na qual a velocidade varia rapidamente de zero na superfície sem deslizamento até a velocidade externa do escoamento invíscido. Prandtl mostrou que, para números de Reynolds elevados, a camada é fina em comparação com o comprimento do corpo e que uma redução assintótica sistemática das equações de Navier-Stokes mantém apenas os termos viscosos dominantes. As equações da camada limite resultantes são parabólicas na direção do escoamento e preveem espessura, atrito superficial e separação. Fora da camada fina, o escoamento potencial invíscido fornece a distribuição de pressão que governa a camada limite.

## Escala da espessura da camada limite

Para uma camada limite laminar sobre uma placa plana com gradiente de pressão nulo, a espessura cresce como
$$\delta \approx 5\frac{x}{\sqrt{Re_x}},\qquad Re_x = \frac{Ux}{\nu}.$$
Com um escoamento semelhante ao da água $U = 0{,}50\text{ m/s}$, distância $x = 1{,}0\text{ m}$ e viscosidade cinemática $\nu = 1{,}0\text{ mm}^2/\text{s} = 1{,}0\times10^{-6}\text{ m}^2/\text{s}$, $Re_x = 0{,}50(1{,}0)/(1{,}0\times10^{-6}) = 5{,}00\times10^5$. Então $\delta \approx 5(1{,}0)/\sqrt{5{,}00\times10^5} = 2{,}24\times10^{-3}\text{ m} = 2{,}24\text{ mm}$. O fator 5 é uma estimativa de engenharia para a espessura da camada limite a 99 por cento; a solução exata de similaridade de Blasius fornece cerca de 5,0 para a mesma convenção. A espessura escala como $x^{1/2}$ com $U$ fixo e como $U^{-1/2}$ com $x$ fixo, porque velocidades maiores afinam a camada viscosa.

## Coeficiente de atrito superficial a partir da escala de Blasius

O coeficiente de atrito superficial local para uma camada limite laminar sobre placa plana é
$$C_f = \frac{0{,}664}{\sqrt{Re_x}}.$$
Para $U = 0{,}50\text{ m/s}$, $x = 1{,}0\text{ m}$ e $\nu = 1{,}0\text{ mm}^2/\text{s}$, $Re_x = 5{,}00\times10^5$ e $1000 C_f = 664/\sqrt{5{,}00\times10^5} = 0{,}939$. Assim, $C_f = 9{,}39\times10^{-4}$. O coeficiente de atrito superficial é adimensional e fornece a tensão de cisalhamento na parede por meio de $\tau_w = \frac{1}{2}\rho U^2 C_f$ (algumas convenções definem $C_f$ com um fator diferente de um meio; a fórmula aqui usa $\tau_w/(\frac{1}{2}\rho U^2)$ de forma consistente). O decaimento em $Re_x^{-0,5}$ significa que o atrito superficial diminui a jusante à medida que a camada limite engrossa e os gradientes de velocidade na parede se enfraquecem.

## Tensão de cisalhamento na parede a partir da camada limite

Combinando o gradiente de Blasius na parede com a definição de atrito superficial, obtém-se a tensão de cisalhamento na parede
$$\tau_w = \frac{0{,}332\,\rho U^2}{\sqrt{Re_x}}.$$
Para água de densidade $1000\text{ kg/m}^3$, $U = 0{,}50\text{ m/s}$, $x = 1{,}0\text{ m}$ e $\nu = 1{,}0\text{ mm}^2/\text{s}$, $Re_x = 5{,}00\times10^5$ e $\tau_w = 0{,}332(1000)(0{,}25)/\sqrt{5{,}00\times10^5} = 0{,}1174\text{ Pa}$. A constante 0,332 vem da solução de similaridade de Blasius para a derivada na parede $f''(0) = 0{,}332$. Como $\tau_w$ depende de $\rho$, ao contrário de $C_f$ escalonado cinematicamente, alterar a densidade do fluido com $\nu$ fixo modifica o cisalhamento na parede e o déficit de momento mesmo quando o campo de velocidades adimensional permanece inalterado.

## Definições e equações governantes

A aproximação da camada limite de Prandtl parte das equações de Navier-Stokes incompressíveis bidimensionais para escoamento estacionário sobre uma superfície de comprimento característico $L$. Seja $x$ ao longo da parede, $y$ normal a ela, e a escala de espessura $\delta$ com $\delta \ll L$. O balanço da continuidade $\partial_x u + \partial_y v = 0$ fornece a velocidade normal $v \sim U\delta/L$. Na equação de quantidade de movimento em x, o termo viscoso $\nu\partial_{xx}u$ escala como $\nu U/L^2$, enquanto $\nu\partial_{yy}u$ escala como $\nu U/\delta^2$. Mantendo a derivada viscosa normal e exigindo que o termo viscoso equilibre a inércia $U\partial_x u \sim U^2/L$, obtém-se $\nu U/\delta^2 \sim U^2/L$, logo $\delta/L \sim Re_L^{-1/2}$. A equação de quantidade de movimento normal mostra que a variação de pressão através da camada limite é $O(\delta/L)$ vezes a variação na direção do escoamento e é desprezada, de modo que $p(x)$ é imposta pelo escoamento invíscido externo. As equações da camada limite de Prandtl resultantes são $\partial_x u + \partial_y v = 0$ e $u\partial_x u + v\partial_y u = -(1/\rho)dp/dx + \nu\partial_{yy}u$, resolvidas com condição de não deslizamento e não penetração em $y = 0$ e $u \to U_e(x)$ quando $y \to \infty$. Para uma placa plana com gradiente de pressão nulo, $dp/dx = 0$ e a similaridade reduz a EDP à EDO de Blasius $f''' + \frac{1}{2}ff'' = 0$ para a função de corrente na variável de similaridade $\eta = y\sqrt{U/(\nu x)}$. A solução numérica fornece $f''(0) = 0{,}332$, a partir da qual $\tau_w = \mu U\sqrt{U/(\nu x)}f''(0) = 0{,}332\rho U^2/\sqrt{Re_x}$ e $\delta_{99} \approx 5x/\sqrt{Re_x}$.

## Dedução

Escale as equações de Navier-Stokes de forma sistemática. A continuidade fornece $\partial u/\partial x \sim U/L$ e, portanto, $\partial v/\partial y \sim U/L$; com espessura $y$ igual a $\delta$, $v \sim U\delta/L$. A aceleração convectiva em x é $u\partial_x u + v\partial_y u \sim U^2/L$ porque ambos os termos escalam da mesma forma (observando que $v\partial_y u \sim (U\delta/L)(U/\delta) = U^2/L$). O termo viscoso é $\nu(\partial_{xx}u + \partial_{yy}u) \sim \nu(U/L^2 + U/\delta^2)$, dominado pela derivada normal quando $\delta \ll L$. Igualando $U^2/L$ a $\nu U/\delta^2$, obtém-se $\delta^2/L^2 \sim \nu/(UL) = 1/Re_L$. Na equação de quantidade de movimento normal, os termos convectivo e viscoso são menores por um fator $\delta/L$ em comparação com o gradiente de pressão, logo $\partial p/\partial y \approx 0$ e $p = p_e(x)$. A EDO de Blasius usa $u = \partial\psi/\partial y$, $v = -\partial\psi/\partial x$ e a similaridade $\psi = \sqrt{\nu U x}f(\eta)$; substituindo, obtém-se $f''' + \frac{1}{2}ff'' = 0$ com $f(0) = f'(0) = 0$ e $f'(\infty) = 1$. O cisalhamento na parede é $\tau_w = \mu(\partial u/\partial y)_0 = \mu U\sqrt{U/(\nu x)}f''(0)$, e $C_f = \tau_w/(\frac{1}{2}\rho U^2) = 2 f''(0)/\sqrt{Re_x}$ com valor numérico $2f''(0) = 0{,}664$.

## Exemplo resolvido

Água com $\rho = 1000\text{ kg/m}^3$ e $\nu = 1\text{ mm}^2/\text{s}$ escoa a $0{,}50\text{ m/s}$ sobre uma placa plana. Em $x = 1{,}0\text{ m}$, determine $Re_x$, a espessura da camada limite, o coeficiente de atrito superficial e a tensão de cisalhamento na parede.
1. Número de Reynolds: $Re_x = UL/\nu = 0{,}50(1{,}0)/(1{,}0\times10^{-6}) = 5{,}00\times10^5$.
2. Espessura: $\delta \approx 5x/\sqrt{Re_x} = 5/707{,}1 = 2{,}24\text{ mm}$.
3. Coeficiente de atrito superficial: $C_f = 0{,}664/\sqrt{5{,}00\times10^5} = 9{,}39\times10^{-4}$.
4. Cisalhamento na parede: $\tau_w = 0{,}332\rho U^2/\sqrt{Re_x} = 0{,}332(1000)(0{,}25)/707{,}1 = 0{,}1174\text{ Pa}$.
A camada limite tem apenas 2,24 mm de espessura a 1 m a jusante, muito mais fina que o comprimento da placa, o que valida a aproximação de camada fina.

## Contraexemplo

Um estudante aplica as fórmulas de camada limite de Blasius para placa plana a um escoamento com forte gradiente de pressão adverso imposto e prevê que a espessura cresce apenas como $x^{1/2}$ e que o cisalhamento na parede permanece positivo. Em um gradiente de pressão adverso $dp/dx > 0$, a camada limite engrossa mais rapidamente, o cisalhamento na parede cai em direção a zero e, eventualmente, o escoamento se separa com fluxo reverso próximo à parede. A solução de Blasius com gradiente de pressão nulo não se aplica; a separação da camada limite exige o termo de gradiente de pressão e é um contraexemplo ao uso indiscriminado de correlações de placa plana. De modo semelhante, em números de Reynolds baixos $Re_L \sim 1$, a hipótese $\delta \ll L$ falha porque a camada viscosa preenche todo o domínio e as equações completas de Navier-Stokes são necessárias.

## Erro comum

Omitir o fator de densidade em $\tau_w = 0{,}332\rho U^2/\sqrt{Re_x}$ ou usar $C_f$ e $\tau_w$ de forma intercambiável confunde um coeficiente adimensional com uma tensão dimensional. Em $Re_x = Ux/\nu$, misturar $x$ em milímetros com $\nu$ em m²/s desloca o número de Reynolds por um fator de mil e, portanto, a espessura da camada limite por cerca de 31,6. Por fim, tratar a camada limite como laminar além do número de Reynolds crítico de transição (da ordem de $5\times10^5$ para uma placa plana lisa) subestima o cisalhamento na parede e a espessura em comparação com escalonamentos de camada limite turbulenta, que têm dependência mais fraca de $Re_x$.

## Conceitos relacionados

Esta aula se baseia nos números de similaridade de Reynolds, Mach e Froude e na análise assintótica da camada limite. Ela fornece a base para a solução de similaridade de Blasius, separação e arrasto e camadas limite turbulentas.
