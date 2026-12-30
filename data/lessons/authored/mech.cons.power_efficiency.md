# Potência mecânica e taxa de transferência de energia

Levantar uma viga de aço lentamente com um guincho manual ou rapidamente com um guindaste transfere exatamente o mesmo trabalho gravitacional, mas o guindaste exige um motor muito mais potente porque entrega essa energia em uma fração do tempo. A potência mecânica quantifica a taxa de transferência de energia, ligando diretamente a força à velocidade, enquanto a eficiência mecânica compara a potência útil de saída com a potência total de entrada sempre que o atrito, o arrasto ou as perdas térmicas drenam energia.

## Definição

A potência mecânica média no intervalo $\Delta t > 0$ ($\text{s}$) é $P_{\text{avg}} = W / \Delta t$, e a potência mecânica instantânea entregue pela força $\mathbf{F}$ ($\text{N}$) a uma partícula que se move com velocidade $\mathbf{v}$ ($\text{m/s}$) é $P = dW/dt = \mathbf{F}\cdot\mathbf{v}$. A potência tem dimensão $[M][L]^2[T]^{-3}$ e unidade SI watt ($\text{W} = \text{J/s} = \text{N}\cdot\text{m/s}$). A eficiência mecânica é a razão adimensional $\eta = P_{\text{out}} / P_{\text{in}} = W_{\text{out}} / W_{\text{in}}$ com $0 \le \eta \le 1$ (frequentemente expressa em porcentagem).

## Potência média e energia ao longo do tempo

Quando uma máquina transfere um trabalho total $W$ durante um intervalo $\Delta t$, a potência média é $P_{\text{avg}} = W / \Delta t$. Reciprocamente, um motor que fornece potência constante $P$ durante um tempo $t$ entrega energia $W = P t$; para um veículo que acelera a partir do repouso em terreno plano com arrasto desprezível, $\frac{1}{2}m v^2 = P t$, logo $v(t) = \sqrt{2Pt/m}$.

## Potência instantânea como força vezes velocidade

Como $dW = \mathbf{F}\cdot d\mathbf{r} = \mathbf{F}\cdot\mathbf{v}\,dt$, a potência instantânea é $P = \mathbf{F}\cdot\mathbf{v} = F v\cos\theta$. Para um veículo subindo uma rampa de inclinação $\sin\theta$ a velocidade constante $v$ contra um arrasto $F_d$, o motor deve fornecer $P = (mg\sin\theta + F_d)v$. Sob arrasto do ar quadrático $F_d = c v^2$, a potência de cruzeiro em regime estacionário escala como $P = c v^3$ — dobrar a velocidade multiplica a potência necessária por oito.

## Eficiência mecânica e perdas parasitas

Caixas de engrenagens, guinchos e motores reais dissipam potência $P_{\text{loss}} = P_{\text{in}} - P_{\text{out}} \ge 0$ na forma de calor e som. Dada a potência útil de saída necessária $P_{\text{out}}$ e a eficiência $\eta$, a potência de entrada necessária é $P_{\text{in}} = P_{\text{out}} / \eta$.

## Dedução

A partir da definição de trabalho ao longo da trajetória de uma partícula, $W(t) = \int_{t_0}^t \mathbf{F}(t')\cdot\mathbf{v}(t')\,dt'$. Derivando em relação ao limite superior $t$ pelo teorema fundamental do cálculo, obtém-se $P(t) = dW/dt = \mathbf{F}(t)\cdot\mathbf{v}(t)$. Somando sobre todas as forças, obtém-se $P_{\text{net}} = \mathbf{F}_{\text{net}}\cdot\mathbf{v} = m\mathbf{a}\cdot\mathbf{v} = d(\frac{1}{2}m v^2)/dt = dK/dt$, a forma diferencial do teorema trabalho-energia.

## Exemplo resolvido

Um guincho elétrico de eficiência $\eta = 0,80$ levanta um caixote de massa $m = 120\text{ kg}$ verticalmente a velocidade constante $v = 2,5\text{ m/s}$ ($g = 10\text{ m/s}^2$). Determine a potência útil de saída $P_{\text{out}}$, a potência elétrica de entrada $P_{\text{in}}$ e a energia total de entrada consumida ao longo de $\Delta t = 20\text{ s}$.

A velocidade de subida constante, a tração no cabo é igual ao peso: $T = mg = (120\text{ kg})(10\text{ m/s}^2) = 1200\text{ N}$. A potência útil de saída é $P_{\text{out}} = T v = (1200\text{ N})(2,5\text{ m/s}) = 3000\text{ W}$. Levando em conta a eficiência, $P_{\text{in}} = P_{\text{out}}/\eta = 3000 / 0,80 = 3750\text{ W}$. Em $20\text{ s}$, a energia de entrada é $E_{\text{in}} = P_{\text{in}}\Delta t = (3750\text{ W})(20\text{ s}) = 75000\text{ J}$. Verificação dimensional: $(\text{N})(\text{m/s}) = \text{J/s} = \text{W}$.

## Casos limites e validade

A velocidade nula ($v = 0$), uma pessoa segurando um peso pesado parado realiza trabalho mecânico nulo e fornece $P = 0\text{ W}$, ainda que os músculos biológicos gastem calor metabólico. Quando $\eta \to 1$, as perdas parasitas desaparecem e $P_{\text{in}} \to P_{\text{out}}$; valores $\eta > 1$ violam a conservação de energia. Para um acionamento de potência constante partindo de $v = 0$, $F = P/v \to \infty$ é não físico, de modo que veículos reais são limitados por torque em baixas velocidades antes de entrarem no regime limitado por potência.

### Erro comum

Os estudantes frequentemente calculam a potência média como $F_{\text{net}} v_{\text{final}}$ em vez de $W/\Delta t = F_{\text{net}} v_{\text{avg}}$ durante uma aceleração uniforme a partir do repouso, superestimando a potência média por um fator de dois. Distinga sempre a potência instantânea na velocidade máxima da potência média ao longo do intervalo.

## Conceitos relacionados

Esta aula se baseia em Trabalho mecânico e no teorema trabalho-energia. Ela se conecta diretamente à lei de Ohm, à resistividade e ao efeito Joule na dissipação de potência elétrica.
