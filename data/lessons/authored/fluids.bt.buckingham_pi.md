# Análise dimensional e teorema de Buckingham Pi

As leis físicas devem ser dimensionalmente homogêneas, de modo que qualquer relação significativa entre variáveis dimensionais pode ser reescrita em termos de grupos adimensionais. O teorema de Buckingham Pi afirma que, se um problema envolve $n$ variáveis dimensionais construídas a partir de $k$ dimensões fundamentais independentes, ele pode ser reduzido a $n - k$ parâmetros adimensionais independentes. Na mecânica dos fluidos, essa redução produz os grupos de Reynolds, Mach, Froude, Strouhal, Euler e coeficiente de arrasto que organizam experimentos e modelos em escala.

## Construção de Buckingham-Pi e coeficiente de arrasto

O teorema de Buckingham Pi diz que $n$ variáveis dimensionais com posto $k$ de sua matriz de dimensões se reduzem a $n - k$ grupos Pi independentes. Para o arrasto sobre uma esfera, as variáveis relevantes $F$, $\rho$, $U$ e o diâmetro $d$ envolvem três dimensões independentes (massa, comprimento e tempo), de modo que um grupo adimensional resulta quando as variáveis são combinadas. O coeficiente de arrasto padrão normaliza a força pela pressão dinâmica vezes a área frontal:
$$C_D = \frac{2F}{\rho U^2 A},\qquad A = \frac{\pi d^2}{4}.$$
Com $F = 1.0\text{ N}$, $\rho = 1000\text{ kg/m}^3$, $U = 2.0\text{ m/s}$ e $d = 0.05\text{ m}$, $A = 1.963\times10^{-3}\text{ m}^2$ e $C_D = 2(1.0)/[1000(4)(1.963\times10^{-3})] = 0.255$. O resultado é adimensional porque a força tem unidades kg m/s² e o denominador $\rho U^2 A$ tem as mesmas unidades.

## Número de Strouhal para desprendimento de vórtices

O número de Strouhal é a frequência adimensional do escoamento periódico, formado a partir da frequência de desprendimento $f$, do comprimento característico $L$ e da velocidade do escoamento $U$:
$$St = \frac{fL}{U}.$$
Com uma esteira de vórtices desprendendo a $f = 100\text{ Hz}$ atrás de um corpo de comprimento $L = 0.05\text{ m}$ em uma corrente de $U = 10\text{ m/s}$, $St = 100(0.05)/10 = 0.500$. Para o escoamento ao redor de um cilindro circular em números de Reynolds moderados, o número de Strouhal permanece próximo de 0,2 em uma ampla faixa, o que o torna uma frequência de desprendimento adimensional prática e permite a previsão em modelos em escala da vibração induzida por vórtices. O grupo não tem dimensões porque $f$ tem unidades 1/s, $L$ tem m e $U$ tem m/s.

## Número de Euler e escala de pressão dinâmica

O número de Euler compara uma diferença de pressão com a pressão dinâmica:
$$Eu = \frac{\Delta p}{\rho U^2}.$$
É o coeficiente adimensional de perda de pressão ou de diferença de pressão em escoamentos internos e externos. Com $\Delta p = 20\text{ kPa}$, $\rho = 1000\text{ kg/m}^3$ e $U = 10\text{ m/s}$, $Eu = 20\,000/[1000(100)] = 0.200$. Às vezes definido com um fator de um meio no denominador como $\Delta p/(\frac{1}{2}\rho U^2)$, a convenção deve ser declarada; qualquer das versões é adimensional e permite comparar perdas de pressão entre velocidades e densidades de escoamento.

## Definições e equações governantes

Seja um problema físico dependente de $n$ variáveis dimensionais $q_1,\dots,q_n$ que podem ser expressas em termos de $k$ dimensões fundamentais independentes, como massa M, comprimento L e tempo T. A matriz de dimensões tem posto $k$. O teorema de Buckingham garante que as variáveis podem ser agrupadas em $r = n - k$ produtos adimensionais independentes $\Pi_1,\dots,\Pi_r$ e que a relação dimensional entre as variáveis pode ser escrita como uma relação apenas entre os grupos Pi. A demonstração constrói cada Pi escolhendo $k$ variáveis repetidas que geram o espaço de dimensões e combinando-as com uma variável restante de cada vez para cancelar todas as dimensões fundamentais. Qualquer outra combinação adimensional é uma função do conjunto independente resultante. Por exemplo, a força de arrasto $F$ sobre uma esfera depende da densidade $\rho$, da velocidade $U$ e do diâmetro $d$ quando a viscosidade está ausente da lista; quatro variáveis com três dimensões fundamentais produzem um grupo Pi $F/(\rho U^2 d^2)$ a menos de uma constante. Adicionar a viscosidade $\mu$ aumenta $n$ para cinco e produz um segundo grupo independente $\rho U d/\mu$, o número de Reynolds. O coeficiente de arrasto e o número de Strouhal são combinações úteis desses grupos Pi básicos.

## Dedução

Para construir um grupo Pi, escreva as dimensões de cada variável como um vetor na base M, L, T: força $[F] = M L T^{-2}$, densidade $[\rho] = M L^{-3}$, velocidade $[U] = L T^{-1}$ e área $[A] = L^2$. Procure expoentes $F^1 \rho^a U^b A^c$ com dimensão resultante um: a massa dá $1 + a = 0$, logo $a = -1$; o tempo dá $-2 - b = 0$, logo $b = -2$; o comprimento dá $1 - 3a - b + 2c = 0$, resultando em $1 + 3 + 2 + 2c = 0$ e $c = -1$. Portanto, $\Pi = F/(\rho U^2 A)$ é adimensional. Para o número de Strouhal, a frequência tem dimensão $T^{-1}$, o comprimento L e a velocidade $L T^{-1}$; multiplicando $f^1 L^1 U^{-1}$ obtém-se $T^{-1} L (L T^{-1})^{-1} = 1$. Para o número de Euler, a pressão tem dimensão $M L^{-1} T^{-2}$ e $\rho U^2$ tem $(M L^{-3})(L^2 T^{-2}) = M L^{-1} T^{-2}$, de modo que a razão é adimensional. Em cada caso, a contagem de dimensões $n - k$ coincide com o número de grupos independentes encontrados.

## Exemplo resolvido

Uma esfera de diâmetro $0.05\text{ m}$ sofre um arrasto de $1.0\text{ N}$ em água de densidade $1000\text{ kg/m}^3$ movendo-se a $2.0\text{ m/s}$. Encontre seu coeficiente de arrasto. Uma esteira de vórtices desprende-se a $100\text{ Hz}$ atrás de um corpo de $0.05\text{ m}$ em uma corrente de $10\text{ m/s}$; encontre o número de Strouhal. Uma perda de pressão de $20\text{ kPa}$ em fluido de $1000\text{ kg/m}^3$ a $10\text{ m/s}$ tem qual número de Euler?
1. Área frontal: $A = \pi(0.05)^2/4 = 1.963\times10^{-3}\text{ m}^2$.
2. Coeficiente de arrasto: $C_D = 2(1.0)/[1000(2.0)^2(1.963\times10^{-3})] = 0.255$.
3. Número de Strouhal: $St = fL/U = 100(0.05)/10 = 0.500$.
4. Número de Euler: $Eu = 20\,000/[1000(10)^2] = 0.200$.
Cada resposta é adimensional; comparar a expressão dimensional com o grupo confirma que massa, comprimento e tempo se cancelam.

## Contraexemplo

Um estudante conta quatro dimensões fundamentais ao incluir a temperatura quando as variáveis são mecânicas e a temperatura nunca aparece; o teorema então prevê poucos grupos Pi e deixa de identificar um parâmetro adimensional real. A contagem de dimensões deve usar apenas as dimensões independentes realmente presentes na lista de variáveis. Outro contraexemplo é tratar dois grupos com o mesmo vetor de dimensões como independentes sem verificar o posto: densidade e viscosidade dinâmica contêm ambas massa, mas sua razão fornece a viscosidade cinemática e adiciona uma combinação independente apenas quando a viscosidade está na lista de variáveis. Omitir uma variável fisicamente relevante, como a viscosidade, da lista não pode ser corrigido pelo teorema; a análise dimensional não pode criar um parâmetro ausente.

## Erro comum

Usar a área errada no coeficiente de arrasto, como a área de superfície molhada em vez da área frontal, altera $C_D$ e sua interpretação física. Confundir o número de Strouhal com uma frequência reduzida ou razão de frequências produz um grupo com escala diferente. No número de Euler, omitir o fator de um meio é uma questão de convenção, mas misturar silenciosamente definições de fontes diferentes cria inconsistências de fator dois. Por fim, tentar reduzir $n$ variáveis com posto $k$ quando o posto da matriz de dimensões é menor que o número de dimensões fundamentais presentes (porque uma dimensão aparece em apenas uma variável) superestima o número de grupos independentes.

## Conceitos relacionados

Esta aula se baseia em Análise dimensional e escala física e nas equações de Navier-Stokes para fluidos newtonianos. Ela fornece a base para os números de semelhança de Reynolds, Mach e Froude e para a modelagem em escala em laboratório.
