# Teoria cinética da pressão e da temperatura do gás ideal

A pressão macroscópica de um gás parece suave e contínua, mas microscopicamente ela surge de bilhões de moléculas colidindo elasticamente contra as paredes do recipiente a cada segundo. A teoria cinética conecta a mecânica newtoniana de partículas pontuais diretamente à termodinâmica, mostrando que a temperatura é proporcional à energia cinética translacional média das moléculas e deduzindo a lei dos gases ideais a partir de primeiros princípios. Esse quadro se aplica a gases clássicos diluídos, nos quais a duração das colisões é desprezível em comparação com os tempos de voo livre.

## Transferência de momento e pressão cinética

Para $N$ moléculas pontuais idênticas de massa $m$ movendo-se isotropicamente dentro de um volume $V$ com densidade de massa $\rho = Nm/V$ e velocidade quadrática média $\langle v^2 \rangle = v_{\text{rms}}^2$, a pressão é igual a
$$P = \frac{1}{3}\frac{N}{V}m\langle v^2 \rangle = \frac{1}{3}\rho v_{\text{rms}}^2 = \frac{2}{3}\frac{U_{\text{tr}}}{V}.$$

## Energia cinética translacional média e temperatura

Igualando $P = \frac{2}{3}(N/V)\langle K \rangle$ à lei dos gases ideais $PV = Nk_B T$, identifica-se a temperatura absoluta com a energia cinética translacional média:
$$\langle K \rangle = \frac{1}{2}m v_{\text{rms}}^2 = \frac{3}{2}k_B T, \qquad U_{\text{tr}} = \frac{3}{2}nRT.$$
À mesma temperatura, átomos leves de hélio e átomos pesados de xenônio têm exatamente a mesma energia cinética translacional média.

## Velocidade quadrática média e escala de efusão

Resolvendo $\frac{1}{2}m v_{\text{rms}}^2 = \frac{3}{2}k_B T$, obtém-se a **velocidade quadrática média** na forma molecular ou molar ($M = N_A m$ em $\text{kg/mol}$):
$$v_{\text{rms}} = \sqrt{\frac{3 k_B T}{m}} = \sqrt{\frac{3 R T}{M}}.$$
Consequentemente, as taxas de efusão e as velocidades quadráticas médias de dois gases à mesma $T$ escalam inversamente como $\sqrt{M_2/M_1}$ (lei de Graham).

## Definição

A **pressão cinética** $P$ ($\text{Pa} = \text{N/m}^2$) é o fluxo médio de momento normal sobre uma parede; a **velocidade quadrática média** $v_{\text{rms}} = \sqrt{\langle v^2 \rangle}$ tem unidade SI $\text{m/s}$; a **constante de Boltzmann** é $k_B = 1,381 \times 10^{-23}\text{ J/K}$ e $R = 8,314\text{ J/(mol}\cdot\text{K)}$. Aplica-se a convenção padrão de sinal para o trabalho $\Delta U = Q - W$ com $W = \int P\,dV$.

## Dedução

Considere uma caixa cúbica de lado $L$ e volume $V = L^3$. Uma molécula com componente de velocidade $v_x$ atinge elasticamente a parede direita ($x = L$), transmitindo à parede um impulso $\Delta p_x = 2m v_x$. O tempo de ida e volta entre colisões com essa parede é $\Delta t = 2L/v_x$, de modo que sua força média é $F_i = \Delta p_x / \Delta t = m v_{x,i}^2 / L$. Somando sobre todas as $N$ moléculas e dividindo pela área da parede $L^2$, obtém-se
$$P = \frac{1}{L^2}\sum_{i=1}^N \frac{m v_{x,i}^2}{L} = \frac{N m}{V}\langle v_x^2 \rangle.$$
Por isotropia, $\langle v_x^2 \rangle = \langle v_y^2 \rangle = \langle v_z^2 \rangle = \frac{1}{3}\langle v^2 \rangle$, o que resulta em $P = \frac{1}{3}(N/V)m\langle v^2 \rangle$. Igualando $PV = Nk_B T$, obtém-se diretamente $\frac{1}{2}m\langle v^2 \rangle = \frac{3}{2}k_B T$.

## Exemplo resolvido

Encontre $v_{\text{rms}}$ para o gás oxigênio ($\text{O}_2$, $M = 0,0320\text{ kg/mol}$) a $T = 300\text{ K}$ e determine a pressão de um gás com densidade $\rho = 1,20\text{ kg/m}^3$ a $v_{\text{rms}} = 500\text{ m/s}$.

Usando $R = 8,314\text{ J/(mol}\cdot\text{K)}$:
$$v_{\text{rms}} = \sqrt{\frac{3(8,314)(300)}{0,0320}} = \sqrt{2,338 \times 10^5} = 483,6\text{ m/s}.$$
Para a pressão:
$$P = \frac{1}{3}\rho v_{\text{rms}}^2 = \frac{1}{3}(1,20\text{ kg/m}^3)(500\text{ m/s})^2 = 1,00 \times 10^5\text{ Pa} = 100\text{ kPa}.$$
Verificação dimensional: $\sqrt{(\text{kg}\cdot\text{m}^2/\text{s}^2)/\text{kg}} = \text{m/s}$, e $(\text{kg/m}^3)(\text{m}^2/\text{s}^2) = \text{N/m}^2 = \text{Pa}$.

## Casos limites e validade

Quando $T \to 0\text{ K}$, a $v_{\text{rms}}$ clássica tende a $0$, embora o movimento quântico de ponto zero mantenha as velocidades dos férmions finitas em gases degenerados. Em temperaturas ultra-relativísticas ($k_B T \gg mc^2$), $E = pc$ altera a relação pressão-energia de $P = \frac{2}{3}u$ para $P = \frac{1}{3}u$. Em alta densidade, os potenciais intermoleculares contribuem com pressão virial além da transferência cinética de momento.

### Erro comum

Substituir a massa molar em gramas por mol (como 32 em vez de $0,032\text{ kg/mol}$) em $\sqrt{3RT/M}$ subestima $v_{\text{rms}}$ por um fator de $\sqrt{1000} \approx 31,6$. Converta sempre $M$ para $\text{kg/mol}$.

## Conceitos relacionados

Esta aula se baseia na Equação de estado do gás ideal e em Colisões elásticas em uma e duas dimensões. Ela prepara diretamente para a Distribuição de velocidades de Maxwell-Boltzmann.
