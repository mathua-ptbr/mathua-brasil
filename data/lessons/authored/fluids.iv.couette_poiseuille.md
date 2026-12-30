# Soluções viscosas exatas: escoamentos de Couette e Poiseuille

Um pequeno conjunto de soluções exatas ilumina o escoamento viscoso porque a inércia ou se anula ou equilibra a pressão de maneira simples, enquanto a viscosidade molda o perfil de velocidade. O escoamento de Couette plano é impulsionado por uma fronteira móvel sem gradiente de pressão e tem perfil linear. O escoamento de Poiseuille plano é impulsionado pela pressão entre placas estacionárias e tem perfil parabólico. O escoamento de Hagen-Poiseuille é a solução correspondente para tubo circular, cuja dependência com a quarta potência do raio controla a resistência e a dissipação na tubulação.

## Perfil de velocidade do Couette plano

Para escoamento permanente incompressível entre placas paralelas separadas por uma folga $h$, com a placa inferior estacionária e a placa superior movendo-se com velocidade $U$, a equação da quantidade de movimento se reduz a $\mu\,d^2u/dy^2 = 0$. Integrando duas vezes e aplicando a condição de não deslizamento $u(0) = 0$, $u(h) = U$, obtém-se
$$u(y) = U\frac{y}{h}.$$
Com $U = 2,0\text{ m/s}$, $h = 10\text{ mm}$ e $y = 4\text{ mm}$, $u = 2,0(4/10) = 0,80\text{ m/s}$. A taxa de cisalhamento é constante, $du/dy = U/h = 200\text{ s}^{-1}$, e a tensão de cisalhamento na parede é $\tau_w = \mu U/h$; para $\mu = 1\text{ mPa s}$ isso vale $0,20\text{ Pa}$. O perfil linear não tem gradiente de pressão e despreza efeitos de entrada e de extremidade.

## Velocidade máxima do Poiseuille plano

Para escoamento permanente impulsionado por pressão entre placas paralelas separadas por $h$ com queda de pressão $\Delta p$ ao longo do comprimento $L$, o perfil é parabólico com máximo no meio da folga:
$$u_{\max} = \frac{h^2\Delta p}{8\mu L}.$$
Com $h = 5\text{ mm} = 0,005\text{ m}$, $\Delta p = 2\text{ kPa} = 2000\text{ Pa}$, $\mu = 10\text{ mPa s} = 0,010\text{ Pa s}$ e $L = 1,0\text{ m}$, $u_{\max} = (2,5\times10^{-5})(2000)/[8(0,010)(1,0)] = 0,625\text{ m/s}$. O perfil é $u(y) = 4u_{\max}(y/h)(1 - y/h)$ com velocidade nula em ambas as paredes. A velocidade máxima escala com a folga ao quadrado e com a queda de pressão e é inversamente proporcional à viscosidade e ao comprimento.

## Escoamento em tubo de Hagen-Poiseuille

Para escoamento laminar através de um tubo circular de raio $R$ impulsionado por uma queda de pressão $\Delta p$ ao longo do comprimento $L$, integrando a equação da quantidade de movimento axial obtém-se a vazão de Hagen-Poiseuille
$$Q = \frac{\pi R^4\Delta p}{8\mu L}.$$
Com diâmetro $d = 10\text{ mm}$ ($R = 0,005\text{ m}$), $\Delta p = 10\text{ kPa}$, $\mu = 5\text{ mPa s}$ e $L = 2,0\text{ m}$,
$$Q = \frac{\pi(0,005)^4(10\,000)}{8(0,005)(2,0)} = 2,454\times10^{-5}\text{ m}^3/\text{s} = 245,44\text{ mL/s}.$$
O perfil de velocidade no tubo é $u(r) = (\Delta p/(4\mu L))(R^2 - r^2)$ e a velocidade média é $Q/(\pi R^2)$. A vazão escala com a quarta potência do raio, de modo que uma redução de 20 por cento no raio reduz a vazão à metade para a mesma queda de pressão.

## Definições e equações governantes

Para escoamento permanente, completamente desenvolvido, incompressível e laminar de um fluido newtoniano com viscosidade constante, a equação de Navier-Stokes se reduz a um equilíbrio entre o gradiente de pressão e a difusão viscosa, pois a aceleração convectiva se anula. Para escoamento entre placas paralelas infinitas com placas em $y = 0$ e $y = h$, a equação da quantidade de movimento em x é $0 = -(1/\rho)dp/dx + \nu\,d^2u/dy^2$. Com gradiente de pressão constante $dp/dx = -\Delta p/L$ e condições de não deslizamento $u(0) = 0$, $u(h) = U$ (placa superior em movimento), integrando duas vezes obtém-se $u(y) = (\Delta p/(2\mu L))y(h-y) + U y/h$. Fazendo $U = 0$ obtém-se o escoamento de Poiseuille plano e fazendo $\Delta p = 0$ obtém-se o escoamento de Couette plano. Para um tubo circular com escoamento axial $u(r)$, o laplaciano em coordenadas cilíndricas é $(1/r)d/dr(r\,du/dr)$, de modo que $0 = -(1/\rho)dp/dx + (\mu/\rho)(1/r)d/dr(r\,du/dr)$. Integrando duas vezes com velocidade finita em $r = 0$ e $u(R) = 0$ obtém-se $u(r) = (\Delta p/(4\mu L))(R^2 - r^2)$, e integrando sobre a seção transversal obtém-se $Q = \int_0^R u(r)2\pi r\,dr = \pi R^4\Delta p/(8\mu L)$. Essas soluções exigem escoamento laminar abaixo do número de Reynolds de transição e condições completamente desenvolvidas longe das regiões de entrada.

## Dedução

Integre diretamente a equação da quantidade de movimento no plano. Com $d^2u/dy^2 = -(1/\mu)dp/dx = G/\mu$ onde $G = \Delta p/L$, uma integração dá $du/dy = (G/\mu)y + C_1$ e uma segunda dá $u(y) = (G/(2\mu))y^2 + C_1 y + C_2$. Para o Poiseuille plano com $u(0) = u(h) = 0$, $C_2 = 0$ e $C_1 = -Gh/(2\mu)$, de modo que $u(y) = (G/(2\mu))y(h-y)$. Seu máximo em $y = h/2$ é $u_{\max} = Gh^2/(8\mu) = h^2\Delta p/(8\mu L)$. Para o escoamento de Couette com $G = 0$, $u'' = 0$ e as condições de contorno $u(0) = 0$, $u(h) = U$ dão $u = Uy/h$. Para um tubo circular, multiplique a equação da quantidade de movimento radial $(d/dr)(r\,du/dr) = -(G/\mu)r$ por $r$ e integre: $r\,du/dr = -Gr^2/(2\mu) + C_1$; a finitude em $r=0$ impõe $C_1=0$; integre novamente para obter $u = -Gr^2/(4\mu) + C_2$; a condição de não deslizamento em $r=R$ dá $C_2 = GR^2/(4\mu)$ e o perfil parabólico. A integral do fluxo usa $\int_0^R r(R^2-r^2)dr = R^4/4$, produzindo $\pi R^4G/(8\mu)$.

## Exemplo resolvido

Um líquido newtoniano entre placas separadas por $10\text{ mm}$ é impulsionado por uma placa superior em movimento a $2,0\text{ m/s}$ sem gradiente de pressão. Encontre a velocidade a $4\text{ mm}$ da placa estacionária. Para um canal de placas com folga de $5\text{ mm}$ com $\Delta p = 2\text{ kPa}$, $\mu = 10\text{ mPa s}$ e $L = 1\text{ m}$, encontre $u_{\max}$. Para um tubo de diâmetro $10\text{ mm}$ com $\Delta p = 10\text{ kPa}$, $\mu = 5\text{ mPa s}$ e $L = 2\text{ m}$, encontre $Q$.
1. Couette: $u = Uy/h = 2,0(4/10) = 0,80\text{ m/s}$.
2. Poiseuille plano: $u_{\max} = (0,005)^2(2000)/[8(0,010)(1,0)] = 0,625\text{ m/s}$.
3. Tubo: $R = 0,005\text{ m}$, $Q = \pi(0,005)^4(10000)/[8(0,005)(2,0)] = 2,454\times10^{-5}\text{ m}^3/\text{s} = 24,54\text{ mL/s}$.
A taxa de cisalhamento de Couette é $U/h = 200\text{ s}^{-1}$ e a velocidade média no tubo é $Q/(\pi R^2) = 0,312\text{ m/s}$ para comparação com $u_{\max} = 2Q/(\pi R^2) = 0,625\text{ m/s}$.

## Contraexemplo

Um estudante usa a fórmula de Hagen-Poiseuille para escoamento turbulento com número de Reynolds $10^5$ e prevê vazões muito menores do que as medidas. No escoamento turbulento em tubos o perfil de velocidade é mais achatado, a tensão de cisalhamento na parede segue uma escala diferente e a queda de pressão escala aproximadamente com $Q^{1,8}$ em vez de linearmente com $Q$; a solução laminar parabólica não se aplica. Outro contraexemplo é aplicar o Poiseuille plano com não deslizamento em ambas as paredes a um escoamento de filme com superfície livre, onde a superfície livre tem tensão de cisalhamento nula em vez de velocidade nula. A condição de contorno errada fornece um perfil com inclinação nula apenas na parede e metade da velocidade máxima correta na superfície.

## Erro comum

Usar o diâmetro do tubo em vez do raio na fórmula da quarta potência subestima a vazão por um fator de dezesseis. No Poiseuille plano, confundir a altura total do canal $h$ com a meia-altura superestima a velocidade máxima por um fator de quatro, pois a fórmula depende da folga ao quadrado. Misturar viscosidade em mPa s com pressão em Pa sem a conversão de $10^{-3}$ desloca as vazões por um fator de mil. Por fim, somar um termo de Couette de parede móvel e um termo de pressão sem verificar os sinais pode fazer os perfis se reforçarem ou se oporem incorretamente.

## Conceitos relacionados

Esta aula se baseia nas equações de Navier-Stokes para fluidos newtonianos e na equação da continuidade para a conservação de massa. Ela fornece a base para resistência laminar em tubulações, dissipação viscosa, camadas limite e teoria da lubrificação.
