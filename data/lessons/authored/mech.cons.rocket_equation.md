# Sistemas de massa variável e a equação do foguete de Tsiolkovsky

Como uma espaçonave acelera no vácuo do espaço profundo sem nada contra o que empurrar? Ela empurra contra o próprio propelente, arremessando gás de exaustão quente para trás a alta velocidade relativa, de modo que a conservação do momento impulsiona o restante do casco para frente. Como a massa do foguete diminui continuamente à medida que o combustível queima, um empuxo constante produz aceleração cada vez maior, levando à equação logarítmica do foguete de Konstantin Tsiolkovsky — a lei fundamental do voo espacial e da mecânica de massa variável.

## Definição

Considere um foguete de massa instantânea $m(t) > 0$ ($\text{kg}$) movendo-se com velocidade $v(t)$ ($\text{m/s}$) em um referencial inercial enquanto ejeta exaustão para trás a velocidade relativa constante $u_{\text{ex}} > 0$ ($\text{m/s}$) em relação ao foguete. A taxa de queima de massa é $R = -dm/dt \ge 0$ ($\text{kg/s}$, dimensão $[M][T]^{-1}$). A massa úmida inicial é $m_0$ e a massa seca final é $m_f$ ($0 < m_f \le m_0$), com razão de massas adimensional $m_0/m_f \ge 1$. O empuxo é $F_{\text{thrust}} = u_{\text{ex}} R = -u_{\text{ex}}(dm/dt)$ ($\text{N}$).

## Empuxo do foguete e aceleração instantânea

No espaço livre ($F_{\text{ext}} = 0$), a equação de movimento do foguete é
$$m\frac{dv}{dt} = u_{\text{ex}} R = -u_{\text{ex}}\frac{dm}{dt}.$$
Em um campo gravitacional vertical uniforme $g$ durante a decolagem ($+y$ para cima), $m\,dv/dt = u_{\text{ex}} R - mg$. A decolagem ocorre somente se o empuxo inicial exceder o peso inicial: $u_{\text{ex}} R > m_0 g$.

## Equação do foguete de Tsiolkovsky e razões de massa

Integrando $dv = -u_{\text{ex}}\,dm/m$ no espaço livre de $(m_0, v_0)$ até $(m_f, v_f)$ obtém-se a equação do foguete de Tsiolkovsky:
$$\Delta v = v_f - v_0 = u_{\text{ex}}\ln\!\left(\frac{m_0}{m_f}\right) \iff \frac{m_0}{m_f} = e^{\Delta v / u_{\text{ex}}}.$$
Como a razão de massas necessária cresce exponencialmente com $\Delta v / u_{\text{ex}}$, dobrar a velocidade de exaustão é exponencialmente mais eficaz do que acumular combustível extra.

## Perdas gravitacionais e acreção contínua de massa

Durante uma queima vertical de duração $t_b$ em gravidade uniforme $g$, integrando $dv/dt = -(u_{\text{ex}}/m)(dm/dt) - g$ acrescenta-se um termo negativo de perda gravitacional:
$$\Delta v = u_{\text{ex}}\ln\!\left(\frac{m_0}{m_f}\right) - g t_b.$$
No processo oposto de massa variável — como areia caindo verticalmente ($v_{\text{in},x} = 0$) sobre uma esteira transportadora que se move horizontalmente a velocidade constante $v$ — manter $v$ constante exige uma força horizontal externa $F_{\text{ext}} = v(dm/dt)$.

## Dedução

No instante $t$, o foguete tem massa $m$ e velocidade $v$, resultando no momento $p(t) = mv$. Ao longo de um intervalo infinitesimal $dt$, ele ejeta massa de exaustão $dm_{\text{ex}} = -dm > 0$ à velocidade $v - u_{\text{ex}}$ no referencial inercial, deixando a massa do foguete $m + dm$ movendo-se a $v + dv$. O momento final do sistema fechado (foguete mais gás ejetado) é
$$p(t + dt) = (m + dm)(v + dv) + (-dm)(v - u_{\text{ex}}) = mv + m\,dv + u_{\text{ex}}\,dm + dm\,dv.$$
Descartando o termo de segunda ordem $dm\,dv$ e impondo $dp/dt = F_{\text{ext}}$ obtém-se $m\,dv/dt + u_{\text{ex}}\,dm/dt = F_{\text{ext}}$, logo $m\,dv/dt = F_{\text{ext}} - u_{\text{ex}}\,dm/dt$. Fazendo $F_{\text{ext}} = 0$ e integrando de $m_0$ até $m_f$ resulta em $\Delta v = u_{\text{ex}}\ln(m_0/m_f)$.

## Exemplo resolvido

Uma sonda de espaço profundo com massa úmida inicial $m_0 = 800\text{ kg}$ aciona um propulsor com velocidade de exaustão $u_{\text{ex}} = 2500\text{ m/s}$ e taxa de queima constante $R = 4\text{ kg/s}$ até que sua massa final caia para $m_f = 200\text{ kg}$ no espaço sem gravidade. Determine o empuxo, a aceleração inicial, a duração da queima e o ganho total de velocidade $\Delta v$.

O empuxo é $F_{\text{thrust}} = u_{\text{ex}} R = (2500\text{ m/s})(4\text{ kg/s}) = 10000\text{ N}$. A aceleração inicial é $a_0 = F_{\text{thrust}}/m_0 = 10000 / 800 = 12,5\text{ m/s}^2$ (subindo para $10000 / 200 = 50\text{ m/s}^2$ pouco antes do fim da queima). O propelente total queimado é $800 - 200 = 600\text{ kg}$, então o tempo de queima é $t_b = 600 / 4 = 150\text{ s}$. Pela equação de Tsiolkovsky com $m_0/m_f = 4$:
$$\Delta v = 2500\ln(4) \approx 2500(1,3863) \approx 3465,74\text{ m/s}.$$
Verificação dimensional: $\ln(m_0/m_f)$ é adimensional, então $\Delta v$ carrega as unidades de $u_{\text{ex}}$ ($\text{m/s}$).

## Casos limites e validade

Quando $m_f = m_0$ (nenhum combustível queimado), $\ln(1) = 0$ e $\Delta v = 0$. Para uma queima pequena $\Delta m = m_0 - m_f \ll m_0$, $\ln(m_0/m_f) \approx \Delta m / m_0$, recuperando o impulso de massa constante $\Delta v \approx u_{\text{ex}}\Delta m / m_0$. A equação clássica do foguete despreza arrasto aerodinâmico, ângulos de arfagem na curva gravitacional e correções relativísticas (que substituem $\Delta v$ pela rapidez $c\,\text{arctanh}(\Delta v/c) = u_{\text{ex}}\ln(m_0/m_f)$ quando $u_{\text{ex}}$ se aproxima de $c$).

### Erro comum

Os estudantes frequentemente aplicam $F_{\text{ext}} = d(mv)/dt = m\,dv/dt + v\,dm/dt$ cegamente a um foguete no espaço vazio. Essa expressão NÃO é invariante por Galileu porque omite o momento carregado pelo gás de exaustão; o termo correto multiplica $dm/dt$ pela velocidade relativa de exaustão $-u_{\text{ex}}$, nunca pela velocidade absoluta $v$.

## Conceitos relacionados

Esta aula se baseia em Momento linear e impulso e em Equações diferenciais separáveis. Ela se conecta à Segunda lei de Newton e equação de movimento e à Relatividade especial e transformações de Lorentz.
