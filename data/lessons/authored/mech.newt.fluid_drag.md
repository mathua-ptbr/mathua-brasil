# Arrasto linear e quadrático em fluidos

Diferentemente do atrito seco entre sólidos, a força resistiva exercida pelo ar ou por um líquido sobre um objeto em movimento se anula em repouso e cresce rapidamente com a velocidade. Em baixas velocidades ou em fluidos viscosos — como uma pequena partícula de poeira assentando no ar ou uma esfera afundando em óleo — o arrasto é proporcional à velocidade (arrasto linear ou de Stokes). Em velocidades mais altas e escalas maiores — como um paraquedista, uma bola de beisebol ou um veículo no ar — a turbulência inercial domina e o arrasto escala com o quadrado da velocidade (arrasto quadrático). Em ambos os regimes, um objeto em queda se aproxima de uma velocidade terminal finita na qual o arrasto equilibra a gravidade.

## Definição

Considere um corpo de massa $m > 0$ ($\text{kg}$) movendo-se com velocidade $\mathbf{v}$ ($\text{m/s}$) através de um fluido estacionário. O arrasto linear é modelado por $\mathbf{F}_d = -b\mathbf{v}$, em que o coeficiente de arrasto linear $b > 0$ tem dimensão $[M][T]^{-1}$ e unidade SI $\text{kg/s} = \text{N}\cdot\text{s/m}$. O arrasto quadrático é modelado por $\mathbf{F}_d = -c\|\mathbf{v}\|\mathbf{v}$ (módulo $c v^2$ oposto a $\mathbf{v}$), em que $c = \frac{1}{2}\rho C_d A > 0$ tem dimensão $[M][L]^{-1}$ e unidade SI $\text{kg/m}$. Para a queda vertical escolhemos $+y$ para baixo, de modo que $m\,dv/dt = mg - F_d(v)$ com $g > 0$.

## Arrasto linear, tempo de relaxação e aproximação exponencial

Para a queda vertical a partir do repouso ($v(0) = 0$) sob arrasto linear $F_d = bv$, a segunda lei de Newton se escreve $m\,dv/dt = mg - bv$. Fazendo $dv/dt = 0$ obtemos a velocidade terminal e o tempo de relaxação característico:
$$v_t = \frac{mg}{b}, \qquad \tau = \frac{m}{b}.$$
A integração fornece $v(t) = v_t(1 - e^{-t/\tau})$, enquanto o deslizamento horizontal sob arrasto linear (sem $g$) decai puramente de forma exponencial como $v(t) = v_0 e^{-t/\tau}$ e para após uma distância total finita $x_{\max} = v_0\tau = m v_0 / b$.

## Arrasto quadrático e velocidade terminal

Para a queda vertical sob arrasto quadrático $F_d = c v^2$, a segunda lei de Newton é $m\,dv/dt = mg - c v^2$. Fazendo $dv/dt = 0$ determinamos a velocidade terminal quadrática:
$$v_t = \sqrt{\frac{mg}{c}} = \sqrt{\frac{2mg}{\rho C_d A}}.$$
Como $v_t \propto \sqrt{m/A}$, objetos mais pesados com a mesma forma caem mais rápido que os mais leves: quadruplicar a massa com seção transversal fixa dobra a velocidade terminal.

## Aceleração instantânea e escolha do regime pelo número de Reynolds

Em qualquer velocidade intermediária $v$ durante a queda para baixo, a aceleração resultante para baixo é diretamente calculável sem resolver a EDO:
$$a = g\left(1 - \frac{v}{v_t}\right) \quad \text{(linear)}, \qquad a = g\left(1 - \frac{v^2}{v_t^2}\right) \quad \text{(quadrático)}.$$
Qual lei de arrasto se aplica depende do número de Reynolds adimensional $\text{Re} = \rho v D / \eta$: o arrasto linear de Stokes vale para $\text{Re} \ll 1$, enquanto o arrasto quadrático domina para $\text{Re} \gtrsim 10^3$.

## Dedução

Partimos da equação do arrasto linear $m\,dv/dt = mg - bv$ com $v(0) = 0$. Dividimos por $m$ e fazemos $\tau = m/b$ e $v_t = mg/b$:
$$\frac{dv}{dt} = \frac{v_t - v}{\tau} \implies \frac{dv}{v_t - v} = \frac{dt}{\tau}.$$
Integramos de $v' = 0$ em $t' = 0$ até $v$ em $t$:
$$-\ln\left(\frac{v_t - v}{v_t}\right) = \frac{t}{\tau} \implies 1 - \frac{v}{v_t} = e^{-t/\tau} \implies v(t) = v_t(1 - e^{-t/\tau}).$$
Para o deslizamento horizontal ($m\,dv/dt = -bv$), a mesma separação fornece $v(t) = v_0 e^{-t/\tau}$ e a integração de $t = 0$ a $\infty$ resulta em uma distância de parada finita $x_{\max} = \int_0^\infty v_0 e^{-t/\tau}\,dt = v_0\tau$.

## Exemplo resolvido

Uma sonda meteorológica de massa $m = 5\text{ kg}$ cai através do ar ($g = 10\text{ m/s}^2$) sob arrasto quadrático com $c = 0.08\text{ kg/m}$. Determine sua velocidade terminal $v_t$ e sua aceleração para baixo no instante em que $v = 15\text{ m/s}$.

Equilibramos o peso com o arrasto quadrático:
$$v_t = \sqrt{\frac{mg}{c}} = \sqrt{\frac{(5\text{ kg})(10\text{ m/s}^2)}{0.08\text{ kg/m}}} = \sqrt{\frac{50}{0.08}} = \sqrt{625} = 25\text{ m/s}.$$
Verificamos as dimensões: $\sqrt{(\text{kg}\cdot\text{m/s}^2)/(\text{kg/m})} = \sqrt{\text{m}^2/\text{s}^2} = \text{m/s}$. Em $v = 15\text{ m/s}$, a força de arrasto é $F_d = c v^2 = 0.08(225) = 18\text{ N}$, logo
$$a = \frac{mg - F_d}{m} = \frac{50 - 18}{5} = 6.4\text{ m/s}^2,$$
o que confere com $g(1 - (15/25)^2) = 10(1 - 0.36) = 6.4\text{ m/s}^2$.

## Casos limites e validade

Quando $b \to 0$ ou $c \to 0$, temos $v_t \to \infty$ e $a \to g$, recuperando a queda livre no vácuo. Para o arrasto linear, quando $t \ll \tau$, a expansão de Taylor $1 - e^{-t/\tau} \approx t/\tau$ fornece $v(t) \approx v_t(t/\tau) = gt$, confirmando que o arrasto é desprezível nos instantes iniciais. Ambos os modelos supõem escoamento estacionário em um fluido uniforme e falham durante aceleração rápida (efeitos de massa adicionada), próximos a números de Mach supersônicos ou em regimes de Reynolds de transição, nos quais o próprio $C_d$ varia fortemente com a velocidade.

### Erro comum

Os estudantes às vezes escrevem o arrasto quadrático como $-cv^2$ em equações unidimensionais com sinal, sem inverter seu sinal quando o projétil se move para cima versus para baixo. Durante um lançamento para cima ($+y$ para cima), tanto a gravidade quanto o arrasto apontam para baixo ($a = -g - (c/m)v^2$); durante a descida, o arrasto aponta para cima ($a = -g + (c/m)v^2$). Escreva sempre $-c|v|v$.

## Conceitos relacionados

Esta aula se apoia na segunda lei de Newton e na equação do movimento e em EDOs lineares de primeira ordem. Ela prepara o terreno para Osciladores harmônicos amortecidos e se conecta a Análise dimensional e escalonamento físico.
