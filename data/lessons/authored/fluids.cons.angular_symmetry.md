# Balanço de momento angular e simetria das tensões

O momento angular é o momento do momento linear em relação a um ponto escolhido. Para um meio contínuo, a conservação do momento angular na ausência de binários de corpo força o tensor de tensões de Cauchy a ser simétrico. A parte antissimétrica da tensão criaria um torque resultante sobre um elemento material infinitesimal com momento de inércia que tende a zero, de modo que ela deve se anular na mecânica dos meios contínuos clássica. Elementos fluidos em rotação carregam momento angular determinado por sua distribuição de massa e sua velocidade angular.

## Momento angular de um elemento fluido em rotação

Para um corpo que gira em torno de um eixo com velocidade angular $\omega$, o momento angular é $L = I\omega$, em que $I$ é o momento de inércia em relação ao eixo. Para um cilindro sólido uniforme de densidade $\rho$, raio $R$ e altura $H$, $I = \frac{1}{2}mR^2 = \frac{1}{2}\rho\pi R^4 H$. Com $\rho = 1000\text{ kg/m}^3$, $R = 0,1\text{ m}$, $H = 0,5\text{ m}$ e $\omega = 4\text{ rad/s}$, o momento angular é
$$L = \frac{1}{2}(1000)\pi(0,1)^4(0,5)(4) = 0,314\text{ kg m}^2/\text{s}.$$
As unidades são massa vezes comprimento ao quadrado por tempo, consistentes com momento linear vezes braço de alavanca.

## Simetria das tensões e a parte simétrica do cisalhamento

O balanço de momento angular sobre um pequeno elemento material retangular mostra que $\sigma_{xy} = \sigma_{yx}$ na ausência de tensões de binário. Se um tensor medido parecer não simétrico, por exemplo $\sigma_{xx} = 100\text{ MPa}$, $\sigma_{yy} = 80\text{ MPa}$, $\sigma_{xy} = 30\text{ MPa}$ e $\sigma_{yx} = 20\text{ MPa}$, a parte simétrica do cisalhamento é $(\sigma_{xy} + \sigma_{yx})/2 = 25\text{ MPa}$. Esse valor é a tensão de cisalhamento que entra no equilíbrio; a diferença $(\sigma_{xy} - \sigma_{yx})/2 = 5\text{ MPa}$ atuaria como uma tensão de binário desequilibrada e é excluída para um meio contínuo não polar.

## Torque necessário para girar um disco de fluido

O análogo rotacional da segunda lei de Newton é $T = I\alpha$, em que $T$ é o torque em relação ao eixo e $\alpha = d\omega/dt$ é a aceleração angular. Para um disco de fluido uniforme de densidade $\rho = 900\text{ kg/m}^3$, raio $R = 0,2\text{ m}$ e espessura $h = 0,02\text{ m}$, o momento de inércia é $I = \frac{1}{2}\rho\pi R^4 h = 0,0452\text{ kg m}^2$. Para acelerá-lo a $\alpha = 2\text{ rad/s}^2$, o torque necessário é $T = (0,0452)(2) = 0,0904\text{ N m}$. O cisalhamento viscoso na parede do recipiente fornece esse torque por meio de uma camada limite em um experimento real.

## Definições e equações governantes

Seja $\mathbf{x}$ a posição em relação a uma origem fixa. O momento angular de um volume material é $\mathbf{L} = \int_V \mathbf{x}\times(\rho\mathbf{u})\,dV$ e seu balanço é $d\mathbf{L}/dt = \int_V \mathbf{x}\times\rho\mathbf{b}\,dV + \int_{\partial V}\mathbf{x}\times(\boldsymbol{\sigma}\mathbf{n})\,dA + \int_V \rho\mathbf{c}\,dV$, em que $\mathbf{c}$ é um binário de corpo por unidade de massa. Para um meio contínuo clássico não polar, $\mathbf{c} = \mathbf{0}$. Aplicando o teorema da divergência ao torque de superfície, obtém-se uma integral de volume cujo integrando inclui o momento da divergência das tensões e o termo $\epsilon_{ijk}\sigma_{kj}$. No limite local, o balanço de momentos se reduz a $\epsilon_{ijk}\sigma_{kj} = 0$, de modo que $\sigma_{ij} = \sigma_{ji}$. Para um cilindro sólido uniforme girando em torno de seu eixo de simetria, a integração de $r^2$ sobre a seção transversal circular dá $I = \int r^2\,dm = \frac{1}{2}mR^2 = \frac{1}{2}\rho\pi R^4 H$. A equação rotacional $T = I\alpha$ decorre da diferenciação de $L = I\omega$ com geometria constante.

## Dedução

Considere um elemento material quadrado infinitesimal de lado $\delta s$ e espessura $\delta z$. A tração de cisalhamento na face superior é $\sigma_{yx}\delta s\delta z$ e na face direita é $\sigma_{xy}\delta s\delta z$. Cada tração atua a um braço de alavanca $\delta s/2$ em relação ao centro do elemento, de modo que o torque resultante em relação a z é $(\sigma_{yx} - \sigma_{xy})(\delta s)^2\delta z$. O momento de inércia do elemento escala como massa vezes $(\delta s)^2$, portanto como $(\delta s)^4\delta z$; sua contribuição para a aceleração angular, portanto, tende a zero mais rapidamente que o torque quando $\delta s\to 0$. Para evitar aceleração angular infinita, o coeficiente deve se anular, o que dá $\sigma_{xy} = \sigma_{yx}$. Para um cilindro em rotação, cascas cilíndricas de raio $r$ têm massa $dm = \rho 2\pi r H\,dr$ e contribuem com $r^2 dm$; integrando de 0 a $R$, obtém-se $\rho\pi H R^4/2$.

## Exemplo resolvido

Um cilindro de fluido uniforme tem densidade $1000\text{ kg/m}^3$, raio $0,1\text{ m}$, altura $0,5\text{ m}$ e velocidade angular $4\text{ rad/s}$. Determine seu momento angular e o torque necessário para que um disco de raio $0,2\text{ m}$, espessura $0,02\text{ m}$ e densidade $900\text{ kg/m}^3$ atinja aceleração angular $2\text{ rad/s}^2$.
1. Momento de inércia do cilindro: $I = \frac{1}{2}(1000)\pi(0,1)^4(0,5) = 0,0785\text{ kg m}^2$.
2. Momento angular: $L = I\omega = 0,0785 \times 4 = 0,314\text{ kg m}^2/\text{s}$.
3. Inércia do disco: $I_d = \frac{1}{2}(900)\pi(0,2)^4(0,02) = 0,0452\text{ kg m}^2$.
4. Torque: $T = I_d\alpha = 0,0452 \times 2 = 0,0904\text{ N m}$.
Ambos os resultados dependem do raio elevado à quarta potência, de modo que dobrar o raio multiplica a inércia por dezesseis.

## Contraexemplo

Um estudante modela um elemento fluido em rotação atribuindo uma matriz de tensões antissimétrica com $\sigma_{xy} - \sigma_{yx}$ não nulo e sem tensão de binário. Esse estado tem um torque desequilibrado sobre cada elemento infinitesimal e não pode satisfazer o balanço de momento angular; a parte antissimétrica deve ou se anular ou ser equilibrada por um campo de tensão de binário fisicamente presente, como em um cristal líquido ou fluido micropolar. Além disso, uma partícula pontual tem momento de inércia nulo, de modo que o argumento do elemento quadrado exige um elemento de tamanho finito; o limite do contínuo leva o tamanho a zero após tomar o balanço de torque.

## Erro comum

Esquecer o fator de um meio no momento de inércia de um cilindro sólido ou usar $I = mR^2$ de um aro superestima o momento angular e o torque por um fator de dois. Outro erro é igualar a parte antissimétrica de um tensor de tensões medido à tensão de cisalhamento física, em vez de tomar a parte simétrica. Por fim, o torque tem unidades N m, não N/m nem J, ainda que N m tenha a mesma dimensão de um joule.

## Conceitos relacionados

Esta aula se baseia na equação de movimento de Cauchy e em Torque e momento angular. Ela fornece a base para tensões principais, objetividade constitutiva e a simetria do tensor de tensões em meios viscosos e elásticos.
