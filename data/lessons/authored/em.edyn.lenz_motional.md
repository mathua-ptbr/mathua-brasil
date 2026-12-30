# Lei de Lenz e força eletromotriz de movimento

Quando uma barra metálica desliza através de um campo magnético estacionário, não existe nenhum campo magnético variável em qualquer ponto do referencial do laboratório — ainda assim, uma força eletromotriz impulsiona corrente pelo circuito! Aqui, a força magnética de Lorentz $q(\mathbf{v}\times\mathbf{B})$ empurra os elétrons de condução diretamente ao longo da haste em movimento, criando a **força eletromotriz de movimento**. Notavelmente, a tensão resultante é igual a $-d\Phi_B/dt$ com exatamente o mesmo sinal negativo da indução por transformador. A lei de Lenz explica por que esse sinal negativo é exigido pela conservação de energia: a corrente induzida sempre cria uma força magnética de frenagem que se opõe ao movimento, garantindo que o trabalho mecânico realizado por um agente externo seja igual ao calor de Joule dissipado no circuito.

## Força eletromotriz de movimento em uma barra condutora deslizando sobre trilhos

Uma barra condutora retilínea de comprimento $L$ deslizando com velocidade $v$ perpendicular tanto ao seu próprio comprimento quanto a um campo magnético uniforme $\mathbf{B}$ desenvolve uma diferença de potencial em circuito aberto (força eletromotriz de movimento) entre suas extremidades:
$$\mathcal{E} = B L v.$$
De modo mais geral, para um segmento de fio movendo-se com velocidade $\mathbf{v}$ através de $\mathbf{B}$, $\mathcal{E} = \int (\mathbf{v}\times\mathbf{B})\cdot d\mathbf{l}$. Usando a regra da mão direita, as cargas positivas são empurradas em direção à extremidade $\mathbf{v}\times\mathbf{B}$, tornando essa extremidade o terminal de maior potencial.

## Corrente induzida, força de frenagem e balanço de potência

Quando a barra deslizante fecha um circuito de trilhos condutores de resistência total $R$, a força eletromotriz de movimento impulsiona a corrente $I = B L v / R$. O campo magnético então exerce uma força de frenagem de Laplace sobre essa barra percorrida por corrente, opondo-se à sua velocidade:
$$F_{\text{brake}} = I L B = \frac{B^2 L^2 v}{R}.$$
Para manter velocidade constante $v$, um agente externo deve fornecer potência mecânica $P_{\text{mech}} = F_{\text{brake}} v = B^2 L^2 v^2 / R$, que é identicamente igual à taxa de aquecimento por efeito Joule $P_{\text{elec}} = I^2 R = \mathcal{E}^2 / R$.

## Força eletromotriz de pico de um gerador de corrente alternada a partir de uma bobina em rotação

Rotacionar uma bobina plana de $N$ espiras e área $A$ com velocidade angular constante $\omega$ em torno de um eixo perpendicular ao campo uniforme $\mathbf{B}$ varia o fluxo senoidalmente como $\Phi_B(t) = B A \cos(\omega t)$. Derivando, obtém-se uma força eletromotriz alternada senoidal:
$$\mathcal{E}(t) = -N\frac{d\Phi_B}{dt} = N B A \omega \sin(\omega t), \qquad \mathcal{E}_{\max} = N B A \omega.$$

## Definição

A força eletromotriz de movimento é o trabalho por unidade de carga realizado pela força magnética $\mathbf{f}_{\text{mag}} = \mathbf{v}\times\mathbf{B}$ ao longo de um condutor em movimento, $\mathcal{E} = \oint (\mathbf{v}\times\mathbf{B})\cdot d\mathbf{l}$, com unidade SI volt ($\text{V} = \text{T}\cdot\text{m}^2/\text{s}$, dimensão $\text{M}\cdot\text{L}^2\cdot\text{T}^{-3}\cdot\text{I}^{-1}$). A força de frenagem $F_{\text{brake}}$ tem unidade newton ($\text{N}$); a velocidade angular $\omega = 2\pi f$ tem unidade $\text{rad/s}$. Convenção de sinal da lei de Lenz: a corrente induzida produz um campo magnético induzido que se opõe à *variação* do fluxo $\Delta\Phi_B$ (não se opõe ao próprio $\mathbf{B}$).

## Dedução

Considere um circuito retangular de trilhos de largura $L$ no plano $xy$ com campo uniforme $\mathbf{B} = B\hat{\mathbf{z}}$ apontando para fora da página e uma barra deslizante em $x(t)$ movendo-se com $\mathbf{v} = v\hat{\mathbf{x}}$. No referencial do laboratório, uma carga $q$ dentro da barra experimenta a força magnética $\mathbf{F}_B = q(\mathbf{v}\times\mathbf{B}) = -q v B \hat{\mathbf{y}}$, empurrando a carga positiva para baixo ao longo da barra. Integrando a força por unidade de carga de $y = L$ até $y = 0$, obtém-se $\mathcal{E} = B L v$. Enquanto isso, o fluxo encerrado é $\Phi_B(t) = B L x(t)$, de modo que $-d\Phi_B/dt = -B L v$, coincidindo em módulo e orientação (horária, cujo campo induzido aponta para dentro da página, $-\hat{\mathbf{z}}$, opondo-se ao fluxo crescente $+\hat{\mathbf{z}}$). Por fim, a corrente descendente $I = B L v/R$ sente a força $\mathbf{F} = I(-L\hat{\mathbf{y}})\times(B\hat{\mathbf{z}}) = -(B^2 L^2 v/R)\hat{\mathbf{x}}$, freando a barra.

## Exemplo resolvido

Uma barra condutora de comprimento $L = 0{,}50\text{ m}$ desliza com velocidade constante $v = 4{,}0\text{ m/s}$ ao longo de trilhos horizontais sem atrito conectados por uma resistência $R = 2{,}0\,\Omega$ dentro de um campo magnético uniforme vertical $B = 0{,}80\text{ T}$. Calcule a força eletromotriz induzida $\mathcal{E}$, a corrente induzida $I$, a força magnética de frenagem $F_{\text{brake}}$ e a potência mecânica $P_{\text{mech}}$.

1. Força eletromotriz de movimento: $\mathcal{E} = B L v = (0{,}80\text{ T})(0{,}50\text{ m})(4{,}0\text{ m/s}) = 1{,}60\text{ V}$.
2. Corrente induzida: $I = \mathcal{E}/R = 1{,}60\text{ V} / 2{,}0\,\Omega = 0{,}80\text{ A}$.
3. Força magnética de frenagem:
$$F_{\text{brake}} = I L B = (0{,}80\text{ A})(0{,}50\text{ m})(0{,}80\text{ T}) = 0{,}32\text{ N}.$$
4. Verificação de potência: $P_{\text{mech}} = F_{\text{brake}} v = (0{,}32\text{ N})(4{,}0\text{ m/s}) = 1{,}28\text{ W}$, coincidindo com $P_{\text{elec}} = I^2 R = (0{,}80)^2(2{,}0) = 1{,}28\text{ W}$.
Verificação de unidades: $\text{T}\cdot\text{m}\cdot(\text{m/s}) = (\text{V}\cdot\text{s/m}^2)\cdot\text{m}^2/\text{s} = \text{V}$.

## Casos limites e validade

- **Limite de circuito aberto ($R \to \infty$):** $I \to 0$ e $F_{\text{brake}} \to 0$, de modo que a barra desliza livremente com arrasto magnético nulo, mantendo tensão constante $\mathcal{E} = B L v$ entre suas extremidades por meio de separação de cargas estática.
- **Limite supercondutor de resistência nula ($R \to 0$):** Qualquer tentativa de alterar o fluxo encerrado induz uma corrente oposta que mantém o fluxo total estritamente constante ($\Phi_{\text{tot}} = \text{const}$, aprisionamento de fluxo magnético).
- **Unificação relativística:** No referencial de repouso da barra em movimento, a transformação de Lorentz converte o campo magnético do laboratório em um campo elétrico $\mathbf{E}' = \mathbf{v}\times\mathbf{B}$, unificando a força eletromotriz de movimento e a indução de Faraday em uma única lei relativística.

### Erro comum

Pensar que a lei de Lenz faz o campo magnético induzido apontar sempre em sentido *oposto* ao campo externo $\mathbf{B}$ — quando o fluxo externo está *diminuindo*, o campo magnético induzido aponta no *mesmo* sentido de $\mathbf{B}$ para se opor à diminuição! Também esquecer que $\mathbf{v}$, $\mathbf{L}$ e $\mathbf{B}$ devem ser mutuamente perpendiculares para que $\mathcal{E} = B L v$.

## Conceitos relacionados

Esta aula baseia-se na lei de Faraday da indução eletromagnética e na força magnética de Lorentz e movimento ciclotrônico. Ela explica a frenagem eletromagnética, os amortecedores de correntes de Foucault e a geração de energia eletromecânica.
