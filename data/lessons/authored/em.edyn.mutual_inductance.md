# Indutância mútua e transformadores acoplados

Quando duas bobinas estão próximas uma da outra ou compartilham um núcleo ferromagnético comum, o fluxo magnético gerado pela corrente $I_1$ na bobina primária atravessa a bobina secundária (e vice-versa). Pelo teorema da reciprocidade de Neumann, o coeficiente de acoplamento mútuo $M$ é simétrico independentemente das formas ou do número de espiras das duas bobinas: $M_{12} = M_{21} = M$. A variação da corrente em uma bobina induz tensão na outra sem qualquer conexão direta por fio. Colocar ambos os enrolamentos em um núcleo de ferro fechado de alta permeabilidade captura quase todo o fluxo ($k \approx 1$), criando o transformador CA que eleva tensões para redes elétricas de longa distância e adapta impedâncias em eletrônica.

## Indutância mútua e fem induzida no secundário

Quando a corrente $I_1(t)$ varia na bobina 1, a fem de circuito aberto induzida na bobina 2 é
$$\mathcal{E}_2 = -M \frac{dI_1}{dt}, \qquad M = \frac{N_2 \Phi_{21}}{I_1} = k\sqrt{L_1 L_2},$$
onde $0 \le k \le 1$ é o **coeficiente de acoplamento** adimensional que mede a fração do fluxo magnético compartilhado entre as bobinas 1 e 2. Para dois solenoides longos coaxiais em que a bobina interna 2 (área $A_2$, espiras $N_2$) está dentro do solenoide externo 1 (comprimento $\ell_1$, espiras $N_1$), $M = \mu_0 N_1 N_2 A_2 / \ell_1$.

## Razões de tensão e corrente do transformador ideal

Em um transformador ideal sem perdas ($k = 1$, resistência dos enrolamentos nula, perda no núcleo desprezível e permeabilidade do núcleo infinita), exatamente o mesmo fluxo magnético $\Phi(t)$ enlaça cada espira tanto do enrolamento primário ($N_1$) quanto do secundário ($N_2$):
$$V_1 = N_1 \frac{d\Phi}{dt}, \quad V_2 = N_2 \frac{d\Phi}{dt} \implies \frac{V_2}{V_1} = \frac{N_2}{N_1}.$$
Pela conservação instantânea de energia ($V_1 I_1 = V_2 I_2$), a corrente se transforma inversamente à tensão:
$$\frac{I_2}{I_1} = \frac{N_1}{N_2}.$$
Um transformador elevador ($N_2 > N_1$) aumenta a tensão enquanto reduz a corrente proporcionalmente.

## Reflexão de impedância através de um transformador ideal

Conectar uma impedância de carga $Z_L$ aos terminais do secundário fixa $Z_L = V_2 / I_2$. Expressando a impedância de entrada do primário $Z_{\text{in}} = V_1 / I_1$ por meio da razão de espiras $a = N_1/N_2$, obtém-se
$$Z_{\text{in}} = \frac{V_1}{I_1} = \frac{(N_1/N_2) V_2}{(N_2/N_1) I_2} = \left(\frac{N_1}{N_2}\right)^2 Z_L.$$
Assim, um transformador adapta uma fonte de alta impedância a uma carga de baixa impedância, como um alto-falante ou uma antena, para maximizar a transferência de potência.

## Definição

A indutância mútua $M = N_2 \Phi_{21}/I_1 = N_1 \Phi_{12}/I_2$ tem unidade SI henry ($\text{H} = \text{Wb/A}$, dimensão $\text{M}\cdot\text{L}^2\cdot\text{T}^{-2}\cdot\text{I}^{-2}$). O coeficiente de acoplamento $k = M/\sqrt{L_1 L_2}$ é adimensional e limitado por $0 \le k \le 1$ pela positividade da energia magnética armazenada. A energia total armazenada em bobinas acopladas percorridas por correntes $I_1, I_2$ é $U_B = \frac{1}{2}L_1 I_1^2 + \frac{1}{2}L_2 I_2^2 \pm M I_1 I_2$, onde o sinal depende de os pontos de enrolamento reforçarem ($+$) ou oporem ($-$) o fluxo um do outro.

## Dedução

Expresse o fluxo mútuo através da espira 2 via teorema de Stokes sobre o potencial vetor no gauge de Coulomb gerado pela espira 1:
$$\Phi_{21} = \int_{S_2} \mathbf{B}_1 \cdot d\mathbf{A}_2 = \oint_{C_2} \mathbf{A}_1 \cdot d\mathbf{l}_2 = \frac{\mu_0 I_1}{4\pi} \oint_{C_2}\oint_{C_1} \frac{d\mathbf{l}_1 \cdot d\mathbf{l}_2}{|\mathbf{r}_2 - \mathbf{r}_1|}.$$
Dividindo por $I_1$, obtém-se a **fórmula de Neumann**:
$$M_{21} = \frac{\mu_0}{4\pi} \oint_{C_2}\oint_{C_1} \frac{d\mathbf{l}_1 \cdot d\mathbf{l}_2}{|\mathbf{r}_2 - \mathbf{r}_1|}.$$
Como a integral dupla é manifestamente inalterada ao trocar os índices $1 \leftrightarrow 2$, $M_{12} = M_{21} = M$ identicamente! Além disso, a positividade de $U_B = \frac{1}{2}(L_1 I_1^2 + L_2 I_2^2 - 2M I_1 I_2) \ge 0$ para todas as correntes reais força o discriminante $M^2 - L_1 L_2 \le 0$, provando que $M \le \sqrt{L_1 L_2}$ ($k \le 1$).

## Exemplo resolvido

Duas bobinas acopladas têm $L_1 = 40\text{ mH}$, $L_2 = 90\text{ mH}$ e coeficiente de acoplamento $k = 0.80$. Separadamente, um transformador ideal com $N_1 = 400$ espiras no primário e $N_2 = 100$ espiras no secundário alimenta uma carga $R_L = 8.0\,\Omega$ a partir de uma fonte CA de $120\text{ V}$ RMS. Encontre $M$, a tensão no secundário $V_2$ e a resistência de entrada refletida no primário $R_{\text{in}}$.

1. Indutância mútua:
$$M = k\sqrt{L_1 L_2} = 0.80\sqrt{(40\text{ mH})(90\text{ mH})} = 0.80\sqrt{3600}\text{ mH} = 0.80(60) = 48\text{ mH}.$$
2. Tensão no secundário: $V_2 = V_1(N_2/N_1) = 120\text{ V}(100/400) = 30\text{ V}$.
3. Resistência refletida no primário:
$$R_{\text{in}} = \left(\frac{N_1}{N_2}\right)^2 R_L = (4)^2 (8.0\,\Omega) = 16 \times 8.0 = 128\,\Omega.$$
Verificação: $I_2 = 30/8 = 3.75\text{ A}$, $I_1 = I_2(N_2/N_1) = 0.9375\text{ A}$ e $V_1/I_1 = 120/0.9375 = 128\,\Omega$.
Verificação de unidades: $\sqrt{\text{H}\cdot\text{H}} = \text{H}$, e $(N_1/N_2)^2\Omega = \Omega$.

## Casos limites e validade

- **Falha em CC ($f \to 0$):** Um transformador não pode transmitir CC constante porque $d\Phi/dt = 0$ induz tensão nula no secundário; a CC simplesmente curto-circuita pela resistência do enrolamento primário.
- **Perdas em transformadores reais:** Em frequências muito baixas, a indutância finita do núcleo consome corrente de magnetização; em frequências altas, as correntes de Foucault no núcleo (suprimidas por aço laminado ou ferrites), a histerese e a indutância de dispersão ($k < 1$) reduzem a eficiência para abaixo de $100\%$.

### Erro comum

Pensar que um transformador elevador cria potência elétrica extra (ele reduz a corrente na exata mesma razão em que eleva a tensão, conservando a potência). Outra armadilha é refletir a impedância de carga linearmente como $(N_1/N_2) Z_L$ em vez de quadraticamente como $(N_1/N_2)^2 Z_L$.

## Conceitos relacionados

Esta aula se baseia em Autoindutância e energia do campo magnético e em Fasores e impedância complexa em CA. Ela fundamenta a transmissão de energia em CA, circuitos de isolação e adaptação de impedância em RF.
