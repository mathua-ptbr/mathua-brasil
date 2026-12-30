# Escoamento não viscoso e as equações de Euler

Quando a viscosidade é desprezível, o tensor de tensões se reduz à pressão isotrópica e o momento de Cauchy se torna a equação de Euler. As equações de Euler combinam a continuidade de massa com o balanço de momento para um fluido não viscoso, e admitem integrais de Bernoulli ao longo de linhas de corrente para escoamento permanente barotrópico. Elas descrevem o movimento suave em larga escala, a aceleração devida à pressão e os gradientes de pressão em linhas de corrente curvas, enquanto camadas limite viscosas e choques exigem física adicional.

## Aceleração de Euler ao longo de uma linha de corrente

Para escoamento não viscoso permanente unidimensional sem força de corpo, a equação de Euler é $u\,du/dx = -(1/\rho)dp/dx$. Para densidade constante e um tubo de corrente reto entre seções separadas por um comprimento $L$, a integração fornece $a = (p_1 - p_2)/(\rho L)$. Com $p_1 = 300\text{ kPa}$, $p_2 = 200\text{ kPa}$, $\rho = 1000\text{ kg/m}^3$ e $L = 10\text{ m}$, $a = (100\times10^3)/(1000\times10) = 10,0\text{ m/s}^2$. A aceleração aponta da pressão alta para a pressão baixa. A relação despreza a viscosidade e assume que a densidade indicada e a diferença de pressão atuam uniformemente ao longo do segmento.

## Balanço vertical de Euler com gravidade

Em um escoamento vertical com z para cima, a equação de Euler inclui a gravidade: $a_z = -(1/\rho)dp/dz - g$. Com densidade $\rho = 1000\text{ kg/m}^3$ e gradiente de pressão vertical $dp/dz = -20\,000\text{ Pa/m}$ (a pressão diminui para cima), $a_z = -(-20\,000)/1000 - 9,81 = 20,0 - 9,81 = 10,19\text{ m/s}^2$ para cima. Em queda livre sem gradiente de pressão, $dp/dz = 0$, o fluido acelera para baixo a $-9,81\text{ m/s}^2$; uma partícula de fluido e seu recipiente caem juntos com diferença de pressão relativa nula. O equilíbrio hidrostático ocorre quando $dp/dz = -\rho g$ e a aceleração se anula.

## Gradiente de pressão normal através de linhas de corrente curvas

Em coordenadas naturais de linha de corrente, a componente normal da equação de Euler equilibra a aceleração centrípeta: $\partial p/\partial n = \rho v^2/R$ com n apontando para o centro de curvatura. Para uma linha de corrente de raio $R = 20\text{ m}$ conduzindo fluido de densidade $1000\text{ kg/m}^3$ a $v = 10\text{ m/s}$, o módulo do gradiente de pressão normal é $\rho v^2/R = 1000(100)/20 = 5000\text{ Pa/m}$. A pressão aumenta em direção ao centro de curvatura, razão pela qual a pressão é menor na parte interna de uma curva e pela qual escoamentos curvos com superfície livre podem sustentar um gradiente de pressão radial.

## Definições e equações governantes

Para um fluido não viscoso sem tensão viscosa, o tensor de tensões de Cauchy é $\sigma_{ij} = -p\delta_{ij}$. Substituindo no momento de Cauchy obtém-se a equação de momento de Euler $\rho(\partial_t\mathbf{u} + (\mathbf{u}\cdot\nabla)\mathbf{u}) = -\nabla p + \rho\mathbf{b}$. Combinada com a continuidade de massa $\partial_t\rho + \nabla\cdot(\rho\mathbf{u}) = 0$, isso forma as equações de Euler. Para escoamento incompressível a densidade é constante e a continuidade se reduz a $\nabla\cdot\mathbf{u} = 0$. Em escoamento permanente unidimensional ao longo de uma linha de corrente com potencial de força de corpo, $u\,du/dx + (1/\rho)dp/dx = b_x$. Em coordenadas naturais de linha de corrente com tangente s e normal n dirigida para o centro de curvatura, a aceleração tem componente tangencial $u\,du/ds$ e componente normal $-u^2/R$ (ou $+u^2/R$ em direção ao centro, dependendo da orientação), de modo que o balanço de momento normal fornece $\partial p/\partial n = \rho u^2/R$ em direção ao centro; a convenção de sinais deve ser declarada explicitamente.

## Dedução

Faça o produto escalar da equação de momento de Euler com o vetor tangente unitário $\hat{\mathbf{t}}$ a uma linha de corrente. Como a aceleração convectiva $(\mathbf{u}\cdot\nabla)\mathbf{u} = u\,du/ds\,\hat{\mathbf{t}} + u^2/R\,\hat{\mathbf{n}}$, em que $\hat{\mathbf{n}}$ aponta para o centro de curvatura, a componente normal do gradiente de pressão deve fornecer a aceleração centrípeta: $-\partial p/\partial n = \rho u^2/R$ com n para fora, ou $+\rho u^2/R$ em direção ao centro. Em um tubo de corrente reto de área constante, $R \to \infty$ elimina o termo normal e a equação tangencial $u\,du/dx = -(1/\rho)dp/dx$ integra-se ao longo de um comprimento curto até a aceleração por diferença de pressão $a = (p_1-p_2)/(\rho L)$ quando a densidade é constante. Com gravidade, a força de corpo por massa é $-g\hat{\mathbf{k}}$, de modo que a componente vertical se torna $a_z = -dp/dz/\rho - g$. Impor $a_z = 0$ fornece o gradiente de pressão hidrostático $dp/dz = -\rho g$.

## Exemplo resolvido

Um líquido não viscoso de densidade $1000\text{ kg/m}^3$ acelera ao longo de uma linha de corrente horizontal de $300\text{ kPa}$ até $200\text{ kPa}$ ao longo de $10\text{ m}$. Determine a aceleração, depois a aceleração vertical para $dp/dz = -20\,000\text{ Pa/m}$ e o gradiente de pressão normal para $v = 10\text{ m/s}$ em uma linha de corrente de raio $20\text{ m}$.
1. Aceleração horizontal: $a = (300 - 200)\times10^3/(1000\times10) = 10,0\text{ m/s}^2$.
2. Aceleração vertical: $a_z = 20\,000/1000 - 9,81 = 10,19\text{ m/s}^2$ para cima.
3. Gradiente normal: $|\partial p/\partial n| = \rho v^2/R = 1000(100)/20 = 5000\text{ Pa/m}$.
4. Verifique o caso limite: se $dp/dz = -1000(9,81) = -9810\text{ Pa/m}$, então $a_z = 0$ e o fluido está hidrostático.

## Contraexemplo

Um estudante aplica a equação de Bernoulli através de uma expansão súbita com forte recirculação e vórtices separados e prevê uma recuperação de pressão igual ao valor ideal não viscoso. Na verdade, a mistura viscosa dissipa energia mecânica no vórtice e a elevação de pressão é menor que a previsão não viscosa. A equação de Euler assume ausência de tensão viscosa, mas um escoamento separado real tem grandes gradientes de velocidade e dissipação; aplicar Euler ou Bernoulli através de um dispositivo com perdas sem um coeficiente de perda é um contraexemplo ao raciocínio não viscoso. Outro contraexemplo é igualar o gradiente de pressão normal a zero em escoamento curvo em tubo; a aceleração centrípeta exige uma diferença de pressão radial medida em toda curva.

## Erro comum

Inverter o sinal da gravidade ou do gradiente de pressão é o erro mais comum; a força de pressão aponta da pressão alta para a baixa, enquanto a gravidade aponta para baixo. Omitir a divisão pela densidade ao calcular $dp/dz/\rho$ deixa uma aceleração com unidades de gradiente de pressão em vez de m/s². Em escoamento curvo, omitir o fator de raio ou usar a curvatura $1/R$ como $R$ corrompe o gradiente normal por um quadrado. Por fim, usar as equações de Euler em uma camada limite viscosa, onde a condição de não deslizamento e a tensão de cisalhamento dominam, fornece previsões erradas de tensão na parede e de separação.

## Conceitos relacionados

Esta aula se baseia na equação de momento de Cauchy e na equação da continuidade para a conservação de massa. Ela fornece a base para a equação de Bernoulli, o escoamento potencial e as equações de Navier-Stokes.
