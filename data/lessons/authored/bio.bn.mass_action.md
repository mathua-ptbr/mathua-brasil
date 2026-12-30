# Lei da ação das massas em redes de reações bioquímicas

Em um sistema químico bem misturado, a taxa de uma reação elementar é proporcional ao produto das concentrações dos reagentes elevadas aos seus coeficientes estequiométricos. Essa lei empírica converte um mecanismo de reação em um sistema de equações diferenciais ordinárias polinomiais. A cinética de ação das massas é o ponto de partida padrão para a cinética enzimática, redes de sinalização e modelos microbianos.

## Hipóteses do modelo

Considere um reator de volume fixo e bem misturado, a temperatura constante, contendo espécies com concentrações $[A],[B],\dots$ em mol/L ou em unidades de concentração arbitrárias. Para uma reação elementar irreversível com coeficientes estequiométricos, a taxa de reação é $k \prod_i [X_i]^{\nu_i}$, em que $k>0$ é a constante de velocidade. O volume é constante, de modo que as derivadas das concentrações são iguais às taxas de produção molar. As reações são elementares e não se incluem gradientes espaciais nem ruído estocástico. Para reações reversíveis, as etapas elementares direta e inversa são tratadas separadamente.

## Lei da ação das massas para reações elementares

Para uma reação elementar bimolecular $A+B\to C$ com constante de velocidade $k>0$, a taxa de reação é $v=k[A][B]$. Para uma reação de primeira ordem $A\to$ produtos, a taxa é $v=k[A]$. A concentração de um produto varia à taxa $+v$ por coeficiente estequiométrico, enquanto a de um reagente varia à taxa $-\nu v$. Para $A+B\to C$, as EDOs da ação das massas são $d[A]/dt=d[B]/dt=-k[A][B]$ e $d[C]/dt=k[A][B]$. As unidades de $k$ dependem da ordem da reação: para primeira ordem, $k$ tem unidades $1/\text{tempo}$; para segunda ordem, $1/(\text{concentração}\cdot\text{tempo})$. Leis de conservação estequiométrica decorrem do fato de que algumas combinações lineares das concentrações têm derivada temporal nula.

## Equilíbrio reversível de primeira ordem

Considere a interconversão reversível de primeira ordem $A\rightleftharpoons B$ com constante de velocidade direta $k_1$ e constante de velocidade inversa $k_2$. A ação das massas fornece $d[A]/dt=-k_1[A]+k_2[B]$ e $d[B]/dt=k_1[A]-k_2[B]$. A concentração total $[A]+[B]=A_0$ é conservada. No equilíbrio, $d[A]/dt=0$, logo $k_1[A]=k_2[B]$ e, portanto, $[B]/[A]=k_1/k_2$. Combinando com $[A]+[B]=A_0$, obtém-se $[B]=\frac{k_1A_0}{k_1+k_2}$ e $[A]=\frac{k_2A_0}{k_1+k_2}$. A taxa de relaxação em direção ao equilíbrio é $k_1+k_2$, de modo que sistemas de primeira ordem com ação das massas se aproximam do equilíbrio exponencialmente.

## Dedução

### Cinética de decaimento de segunda ordem

Para um decaimento de segunda ordem que obedece a $d[A]/dt=-k[A]^2$ com $A(0)=A_0>0$, a separação de variáveis fornece $\int_{A_0}^{A} -\frac{dA}{A^2}=\int_0^t k\,dt$. Integrando, obtém-se $\frac{1}{A}-\frac{1}{A_0}=kt$, logo $A(t)=\frac{A_0}{1+kA_0t}$. Diferentemente do decaimento de primeira ordem, a meia-vida depende da concentração inicial e é $t_{1/2}=1/(kA_0)$. A concentração diminui lentamente em tempos longos porque a taxa $kA^2$ tende a zero à medida que $A$ se torna pequeno. Para uma reação bimolecular com concentrações iguais e fator estequiométrico dois, o coeficiente efetivo que multiplica $A^2$ é $2k$; é preciso acompanhar a estequiometria ao aplicar a fórmula.

## Exemplo resolvido

Para um decaimento de segunda ordem com $k=0,05$ por concentração por hora e $A_0=4$, após $t=5$ horas tem-se $A(5)=\frac{4}{1+0,05\cdot 4\cdot 5}=\frac{4}{1+1}=2$. A meia-vida é $1/(kA_0)=1/(0,05\cdot 4)=5$ horas, o que é consistente com o cálculo. Para a reação reversível $A\rightleftharpoons B$ com $k_1=2$ por hora, $k_2=1$ por hora e $A_0=30$, o equilíbrio tem $[B]=2\cdot 30/(2+1)=20$ e $[A]=10$. A razão $[B]/[A]=2$ é igual a $k_1/k_2$. A taxa de relaxação é $k_1+k_2=3$ por hora, de modo que uma pequena perturbação decai como $e^{-3t}$.

## Contraexemplo e limitações

A ação das massas para uma etapa elementar não é válida como lei de velocidade completa para um mecanismo enzimático de várias etapas quando os intermediários não estão em estado estacionário; aplicar cegamente $k[A][B]$ pode ignorar a saturação. Para uma reação com estequiometria $2A\to P$, escrever $d[A]/dt=-k[A]^2$ omite o fator estequiométrico e fornece a meia-vida errada por um fator de dois. Sistemas reversíveis de ação das massas também podem ter restrições de balanço detalhado quando existem ciclos; constantes diretas e inversas arbitrárias em torno de um ciclo violam a termodinâmica e podem produzir fluxo líquido não físico. Por fim, a ação das massas ignora a inhomogeneidade espacial e o ruído molecular em números de cópias pequenos.

### Erro comum

Os estudantes frequentemente escrevem a taxa bimolecular como $k([A]+[B])$ ou $k[A]/[B]$ em vez de $k[A][B]$. Também esquecem que a concentração do produto aumenta à mesma taxa com que os reagentes diminuem apenas quando os coeficientes estequiométricos coincidem. Para o decaimento de primeira ordem, usam por engano a meia-vida de segunda ordem $1/(kA_0)$ em vez de $\ln 2/k$. Por fim, ao integrar $d[A]/dt=-k[A]^2$, podem omitir a concentração inicial do denominador e escrever $A=A_0/(1+kt)$.

## Conceitos relacionados

Esta aula se apoia em equações diferenciais separáveis e multiplicação de matrizes. Ela conduz à cinética de Michaelis-Menten, à regulação de Hill e às redes de regulação gênica.
