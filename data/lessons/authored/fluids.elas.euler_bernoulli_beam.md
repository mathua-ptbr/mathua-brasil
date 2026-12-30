# Flexão de vigas de Euler-Bernoulli

Uma viga esbelta resiste a cargas transversais principalmente por meio da rigidez à flexão $EI$, o produto do módulo de Young pelo segundo momento de área. A teoria de vigas de Euler-Bernoulli assume que seções transversais planas permanecem planas e perpendiculares ao eixo neutro deformado, despreza a deformação por cisalhamento e é válida quando o comprimento é muito maior que a altura. Integrar a relação momento-curvatura ao longo da viga com as condições de contorno fornece a deflexão, a inclinação e a tensão interna para casos de carregamento comuns.

## Deflexão de viga em balanço sob carga na extremidade

Para uma viga em balanço de comprimento $L$ com uma carga concentrada $P$ na extremidade livre e rigidez à flexão $EI$, a deflexão na extremidade é
$$\delta = \frac{PL^3}{3EI}.$$
Com $P = 100\text{ N}$, $L = 2,0\text{ m}$, $E = 200\text{ GPa}$ e $I = 100\text{ cm}^4 = 100\times10^{-8}\text{ m}^4 = 1,00\times10^{-6}\text{ m}^4$, $EI = 2,00\times10^5\text{ N m}^2$. Então $\delta = 100(8)/[3(2,00\times10^5)] = 1,33\times10^{-3}\text{ m} = 1,33\text{ mm}$. A deflexão escala com o cubo do comprimento, de modo que pequenas variações de comprimento afetam fortemente estruturas rígidas.

## Tensão de flexão em uma viga simplesmente apoiada

Uma viga simplesmente apoiada de comprimento $L$ sob carga uniforme $w$ tem momento fletor máximo $M_{\max} = wL^2/8$ no meio do vão. Para uma seção transversal retangular de largura $b$ e altura $h$, o segundo momento é $I = bh^3/12$ e a distância à fibra extrema é $c = h/2$, logo
$$\sigma_{\max} = \frac{M_{\max}c}{I} = \frac{6M_{\max}}{bh^2}.$$
Com $w = 1000\text{ N/m}$, $L = 4\text{ m}$, $b = 100\text{ mm}$ e $h = 200\text{ mm}$, $M_{\max} = 2000\text{ N m}$, e $\sigma_{\max} = 6(2000)/[(0,1)(0,2)^2] = 3,00\text{ MPa}$. As fibras extremas suportam tensões de tração e compressão iguais a esse valor.

## Deflexão de viga em balanço sob carga uniforme

Para uma viga em balanço de comprimento $L$ suportando uma carga uniforme $w$ por unidade de comprimento, a dupla integração de $EI\,d^2v/dx^2 = M(x) = -w(L-x)^2/2$ com condições de contorno de extremidade engastada e livre fornece a deflexão na extremidade livre
$$\delta = \frac{wL^4}{8EI}.$$
Com $w = 1000\text{ N/m}$, $L = 2,0\text{ m}$, $E = 200\text{ GPa}$ e $I = 100\text{ cm}^4 = 1,00\times10^{-6}\text{ m}^4$, $\delta = 1000(16)/[8(2,00\times10^5)] = 0,010\text{ m} = 10,0\text{ mm}$. O momento fletor máximo ocorre na extremidade engastada e é igual a $wL^2/2 = 2000\text{ N m}$, o dobro do momento de pico de uma viga simplesmente apoiada com o mesmo vão e carga.

## Definições e equações governantes

A equação de viga de Euler-Bernoulli relaciona a deflexão transversal $v(x)$ à carga distribuída $q(x)$, ao momento fletor $M(x)$ e à força cortante $V(x)$ por meio de $EI\,d^2v/dx^2 = M(x)$, $dM/dx = V(x)$, $dV/dx = -q(x)$ e, portanto, $EI\,d^4v/dx^4 = q(x)$ para $EI$ constante. A deformação por flexão a uma distância $y$ do eixo neutro é $\varepsilon_{xx} = -y\,d^2v/dx^2 = -yM/(EI)$. Para um material elástico linear $\sigma_{xx} = E\varepsilon_{xx} = -My/I$. As seções transversais permanecem planas e normais ao eixo neutro, e a deformação por cisalhamento transversal é desprezada, o que restringe a validade a vigas esbeltas com razão vão-altura acima de cerca de dez e inclinações pequenas em comparação com a unidade. As condições de contorno são essenciais: uma extremidade engastada tem $v = 0$ e $dv/dx = 0$, uma extremidade apoiada tem $v = 0$ e $M = 0$, e uma extremidade livre tem $M = 0$ e $V = 0$. O segundo momento de área em relação ao eixo de flexão é $I = \int y^2\,dA$; para um retângulo de largura $b$ e altura $h$ é $bh^3/12$. As unidades exigem $E$ em Pa, $I$ em m^4 e $L$ em m, de modo que $EI$ tem unidades N m² e $PL^3/(EI)$ tem unidades m.

## Dedução

Para uma viga em balanço com carga concentrada na extremidade livre, o momento fletor na posição $x$ medida a partir da extremidade engastada é $M(x) = -P(L-x)$. Integrando $EI\,v'' = M$ uma vez obtém-se $EI\,v' = -P(Lx - x^2/2) + C_1$; a condição de engastamento $v'(0) = 0$ fornece $C_1 = 0$. Integrando novamente obtém-se $EI\,v = -P(Lx^2/2 - x^3/6) + C_2$; a condição de engastamento $v(0) = 0$ fornece $C_2 = 0$. Calculando em $x = L$ obtém-se $v(L) = -P(L^3/2 - L^3/6)/(EI) = -PL^3/(3EI)$, com módulo $PL^3/(3EI)$. Para uma carga uniforme, $M(x) = -w(L-x)^2/2$; duas integrações com as condições de engastamento fornecem $v(x) = -w(x^4 - 4Lx^3 + 6L^2x^2)/(24EI)$? Em $x = L$ isso se simplifica para $-wL^4/(8EI)$. Em ambos os casos a tensão extrema decorre de $\sigma = Mc/I$ com $c = h/2$ para uma seção simétrica, e substituindo $I = bh^3/12$ obtém-se $\sigma = 6M/(bh^2)$.

## Exemplo resolvido

Uma viga em balanço de aço tem $E = 200\text{ GPa}$, $I = 100\text{ cm}^4$, comprimento $2\text{ m}$ e uma carga na extremidade livre de $100\text{ N}$. Determine sua deflexão na extremidade e, em seguida, determine a tensão de flexão máxima em uma viga simplesmente apoiada de vão $4\text{ m}$, carga uniforme $1000\text{ N/m}$, largura $100\text{ mm}$ e altura $200\text{ mm}$. Determine também a deflexão na extremidade da viga em balanço sob carga uniforme de $1000\text{ N/m}$.
1. Rigidez à flexão: $I = 100\times10^{-8} = 1,00\times10^{-6}\text{ m}^4$, logo $EI = 200\times10^9 \times 1,00\times10^{-6} = 2,00\times10^5\text{ N m}^2$.
2. Deflexão sob carga concentrada: $\delta = PL^3/(3EI) = 100(8)/(3\times2,00\times10^5) = 1,33\text{ mm}$.
3. Momento em viga simplesmente apoiada: $M = wL^2/8 = 1000(16)/8 = 2000\text{ N m}$.
4. Tensão de flexão: $\sigma = 6M/(bh^2) = 12000/[(0,1)(0,2)^2] = 3,00\text{ MPa}$.
5. Deflexão da viga em balanço sob carga uniforme: $\delta = wL^4/(8EI) = 1000(16)/(8\times2,00\times10^5) = 10,0\text{ mm}$.

## Contraexemplo

Uma viga curta e alta com razão vão-altura abaixo de três, carregada por cisalhamento, é prevista pela teoria de Euler-Bernoulli como defletindo principalmente por flexão, mas a deflexão medida é significativamente maior porque a deformação por cisalhamento transversal deixa de ser desprezível. A teoria de Euler-Bernoulli omite o termo de cisalhamento $V/(\kappa GA)$ e, portanto, subestima a deflexão em vigas altas. De modo semelhante, deflexões grandes além das hipóteses de inclinação pequena exigem teoria não linear de vigas; a teoria linear de Euler-Bernoulli não consegue capturar o estiramento de membrana nem a curva não linear de carga-deflexão de uma viga em balanço altamente flexível.

## Erro comum

Usar o diâmetro ou o raio no lugar do segundo momento de área é um erro comum; para vigas é preciso $I = bh^3/12$, não a área $A$ nem o momento polar. Esquecer de converter $\text{cm}^4$ para $\text{m}^4$ com o fator $10^{-8}$ torna as deflexões erradas por um fator de cem milhões. Na tensão de flexão, usar a altura total $h$ em vez da meia-altura $c = h/2$ dobra a tensão, e usar o expoente errado de $h$ em $6M/(bh^2)$ ignora o cubo em $I$ que cancela uma potência de $h$ contra $c$.

## Conceitos relacionados

Esta aula baseia-se nos parâmetros de Lamé, no módulo de Young e no coeficiente de Poisson e em problemas de valor de contorno para equações diferenciais ordinárias. Ela fornece a base para a flambagem de colunas de Euler, vibrações de vigas e aplicações de mecânica estrutural da elasticidade.
