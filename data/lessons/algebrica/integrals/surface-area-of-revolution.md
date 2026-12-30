> Conteúdo adaptado de [Algebrica](https://algebrica.org/surface-area-of-revolution/), CC BY-NC 4.0

## A área lateral de um tronco de cone

Neste verbete veremos como a área de uma superfície gerada por um arco de curva em rotação em torno de uma reta é calculada por meio da integral definida. Como já foi repetido várias vezes nos diversos verbetes sobre o tema, as integrais têm uma conexão muito estreita com a geometria e não são meramente ferramentas analíticas. Antes de nos lançarmos à explicação, porém, vale a pena dar um pequeno passo atrás e recordar algumas noções de geometria elementar.

Para isso, partiremos de um cone circular reto (isto é, um cone cujo eixo é perpendicular à base) com geratriz \(\ell\). Lembre-se de que a geratriz é o comprimento do segmento inclinado que une o vértice a um ponto da circunferência da base, e é obtida pela fórmula:

\[\ell = \sqrt{h^2 + r^2} \tag{1}\]

Esta expressão deve ser muito familiar para você, em que \(h\) é a altura e \(r\) é o raio da base do cone. Não é nada mais do que o teorema de Pitágoras aplicado ao cone, em que a geratriz é a hipotenusa do triângulo retângulo e \(h\) e \(r\) são os seus catetos. Um cone como o que acabamos de descrever se planifica no plano em um setor circular de raio \(\ell\) cujo arco tem comprimento \(2\pi r,\) igual ao comprimento da circunferência da base. Como a área de um setor circular é metade do produto do raio pelo comprimento do arco, a área lateral do cone pode ser escrita como:

\[S=\pi r\ell \tag{2}\]

Considere agora um tronco de cone com raios \(r_1\) e \(r_2,\) com \(r_1\lt r_2,\) e geratriz \(\ell.\) Denotamos por \(L_1\) a geratriz do cone de raio \(r_1\) e por \(L_2\) a do cone de raio \(r_2.\) Os dois cones são semelhantes porque têm o mesmo vértice e bases paralelas, enquanto suas geratrizes satisfazem \(L_2-L_1=\ell.\) Podemos, portanto, escrever a seguinte relação:

\[\frac{r_1}{L_1}=\frac{r_2}{L_2}\]

Desta proporção e da relação entre as três geratrizes obtêm-se os seguintes comprimentos:

\[L_1=\frac{r_1\ell}{r_2-r_1} \qquad L_2=\frac{r_2\ell}{r_2-r_1}\]

A área lateral do tronco é dada pela diferença entre as áreas laterais dos dois cones, e a fórmula \((2)\) pode ser reescrita como:

\[
\begin{align}
S &= \pi r_2L_2-\pi r_1L_1 \\[6pt]
  &= \frac{\pi\ell r_2^2}{r_2-r_1}-\frac{\pi\ell r_1^2}{r_2-r_1} \\[6pt]
  &= \frac{\pi\ell(r_2^2-r_1^2)}{r_2-r_1} \\[6pt]
  &= \pi(r_1+r_2)\ell
\end{align}
\]

Introduzimos agora o raio médio \(\bar r=(r_1+r_2)/2\) para escrever a fórmula de forma mais compacta:

\[S=2\pi\bar r\ell \tag{3}\]

Observe que, se os dois raios coincidem, o tronco degenera em um cilindro e a área se torna \(2\pi r\ell,\) enquanto, se um dos dois se anula, recupera-se a área lateral do cone.

## Da soma à integral

Após esta tediosa introdução geométrica, chegamos finalmente à parte que diz respeito às integrais. Seja \(f\) uma função não negativa de classe \(C^1\) (isto é, diferenciável e com derivada \(f'\) contínua) no intervalo fechado \([a,b],\) e seja \(\Sigma\) a superfície gerada pela revolução completa do seu gráfico em torno do eixo \(x\). Considere uma partição do intervalo:

\[a=x_0 \lt x_1 \lt \dots \lt x_n=b\]

Agora, no subintervalo \([x_{k-1},x_k]\) substituímos o arco da curva pela corda que une seus extremos. Ao girar a corda, gera-se um tronco de cone cujos raios são as ordenadas dos extremos, enquanto sua geratriz é o comprimento da própria corda. Recordando a fórmula \((1)\) obtemos:

\[\ell_k=\sqrt{(\Delta x_k)^2+\big(f(x_k)-f(x_{k-1})\big)^2}\]

Pelo teorema do valor médio existe um ponto \(\xi_k\) interior ao subintervalo para o qual a diferença das ordenadas é igual a \(f'(\xi_k)\Delta x_k.\) Colocando \((\Delta x_k)^2\) em evidência sob o radical, a fórmula se torna:

\[\ell_k=\sqrt{1+\big[f'(\xi_k)\big]^2} \ \Delta x_k\]

Neste ponto, somando as contribuições dos troncos individuais de acordo com a fórmula \((3)\) obtém-se a área da superfície, que é aproximadamente dada pela seguinte soma:

\[\Sigma_n=\pi\sum_{k=1}^{n}\big(f(x_{k-1})+f(x_k)\big)\sqrt{1+\big[f'(\xi_k)\big]^2} \ \Delta x_k \tag{4}\]

Atenção! A expressão \((4)\) não é uma soma de Riemann, porque cada parcela envolve três pontos distintos do mesmo subintervalo: as ordenadas nos dois extremos e a derivada no ponto fornecido pelo teorema do valor médio. A passagem ao limite exige um pouco de trabalho extra, que veremos em um instante.

- - -

Deixe-me dizer desde já que os passos que se seguem podem parecer pouco imediatos à primeira vista, mas garanto que, em uma segunda leitura, se revelarão consideravelmente mais claros. Portanto, não abandone a luta antes de vencê-la e resista um pouco mais. O momento em que você se sentir exausto será o momento em que tudo se tornará óbvio para você. Com um pouco de abstração (ou melhor, porque alguém já fez isso antes de nós), definimos:

\[M=\max_{[a,b]}\sqrt{1+[f'(x)]^2}\]

Sabemos que este máximo existe porque \(f'\) é contínua em um intervalo fechado e limitado. Para cada índice \(k\) escrevemos agora a soma das duas ordenadas, isolando o valor no ponto \(\xi_k\) fornecido pelo teorema do valor médio:

\[f(x_{k-1})+f(x_k)=2f(\xi_k)+\eta_k\]
\[\eta_k=\big(f(x_{k-1})-f(\xi_k)\big)+\big(f(x_k)-f(\xi_k)\big)\]

Como \(f\) é contínua em um intervalo compacto, ela também é uniformemente contínua. Definindo \(\delta=\max_{1\leq k\leq n}\Delta x_k,\) denotamos por \(\omega(\delta)\) o seu módulo de continuidade. Os pontos \(x_{k-1},\) \(x_k\) e \(\xi_k\) estão a uma distância de no máximo \(\delta\) entre si, logo vale \(|\eta_k|\leq2\omega(\delta).\) A diferença entre \(\Sigma_n\) e a soma construída com o ponto \(\xi_k\) pode ser representada pela seguinte relação:

\[\left|\Sigma_n-2\pi\sum_{k=1}^{n}f(\xi_k)\sqrt{1+\big[f'(\xi_k)\big]^2} \ \Delta x_k\right|\leq2\pi M\omega(\delta)(b-a)\]

Fazendo a malha \(\delta\) da partição tender a zero, a continuidade uniforme garante que \(\omega(\delta)\) tende a zero, de modo que o lado direito da expressão se anula. A soma que resta é agora uma soma de Riemann da função contínua \(2\pi f\sqrt{1+(f')^2}\) relativa aos pontos \(\xi_k,\) e, como sabemos pelos critérios de integrabilidade de Riemann, ela converge para a integral dessa mesma função. Podemos, portanto, escrever a área da superfície como:

\[S=2\pi\int_a^b f(x)\sqrt{1+\big[f'(x)\big]^2} \ dx \tag{5}\]

Para superfícies regulares existe também uma definição paramétrica da área. No presente caso ela coincide com o limite que acabamos de obter, que tomamos como a definição da área de \(\Sigma.\)

> Observe que, se \(f\) muda de sinal, a fórmula \((5)\) permanece válida com \(f\) substituída por \(|f|,\) porque o raio de cada tronco é a distância entre a curva e o eixo. Cabe um esclarecimento para o método dos discos, em que o raio aparece ao quadrado e o valor absoluto é, portanto, supérfluo.

## O elemento de superfície

A fórmula \((5)\) é o produto de dois fatores: o comprimento \(ds=\sqrt{1+[f'(x)]^2} \ dx\) introduzido para o comprimento de arco e o comprimento da circunferência traçada pelo ponto da curva ao girar. Denotando por \(r\) a distância do ponto ao eixo de revolução, definimos o elemento de superfície como:

\[dS=2\pi r \ ds \tag{6}\]

Toda variante da fórmula é obtida escolhendo \(r\) e \(ds\) de acordo com a configuração do problema, sem refazer a construção do zero a cada vez, e isso é inevitavelmente muito útil. Para um resumo dos diversos casos, tenha em mente a seguinte tabela:


|                                                   |                                                                             |
| ------------------------------------------------- | --------------------------------------------------------------------------- |
| Gráfico de \(f\) em torno do eixo \(x\)                   | \[2\pi\int_a^b f(x)\sqrt{1+\big[f'(x)\big]^2} \ dx\]                        |
| Gráfico de \(f\) em torno do eixo \(y\), com \(a\geq0\)    | \[2\pi\int_a^b x\sqrt{1+\big[f'(x)\big]^2} \ dx\]                           |
| Gráfico de \(f\) em torno da reta \(y=c\)                 | \[2\pi\int_a^b\lvert f(x)-c\rvert\sqrt{1+\big[f'(x)\big]^2} \ dx\]                        |
| Curva paramétrica em torno do eixo \(x\)               | \[2\pi\int_{t_0}^{t_1}\lvert y(t)\rvert\sqrt{\big[x'(t)\big]^2+\big[y'(t)\big]^2} \ dt\] |


Na segunda linha o raio é a abscissa do ponto e a condição \(a\geq0\) impede que a curva cruze o eixo de revolução. A última linha usa o elemento de comprimento na forma paramétrica e cobre também curvas que não são gráficos de funções. Se a rotação cobre a mesma porção de superfície mais de uma vez, a integral conta sua área com a mesma multiplicidade.

## Exemplo 1

Calculamos a área da esfera de raio \(r\) como a superfície gerada pela rotação da semicircunferência \(f(x)=\sqrt{r^2-x^2}\) em torno do eixo \(x\). A função não é de classe \(C^1\) nos extremos, então aplicamos a fórmula \((5)\) em \([-r+\varepsilon,r-\varepsilon]\) e passamos ao limite quando \(\varepsilon\to0.\) Para \(-r\lt x\lt r\) a derivada da função é igual a:

\[f'(x)=-\frac{x}{\sqrt{r^2-x^2}}\]

Com algumas substituições algébricas obtemos:

\[1+\big[f'(x)\big]^2=1+\frac{x^2}{r^2-x^2}=\frac{r^2}{r^2-x^2}\]

O fator \(\sqrt{r^2-x^2}\) da ordenada cancela o do denominador, e o produto que aparece na fórmula \((5)\) se reduz a uma constante:

\[f(x)\sqrt{1+\big[f'(x)\big]^2}=\sqrt{r^2-x^2}\cdot\frac{r}{\sqrt{r^2-x^2}}=r\]

O produto admite uma extensão contínua igual a \(r\) também nos extremos, de modo que a integral imprópria é:

\[S=2\pi\int_{-r}^{r}r \ dx=4\pi r^2\]

A esfera de raio \(r\) tem, portanto, área \(4\pi r^2,\) como sabemos pelas noções de geometria elementar que trazemos do ensino médio. Observe como a área de uma zona esférica depende apenas da distância entre os dois planos paralelos que a limitam, e não de sua posição em relação ao centro. Isso significa que uma zona esférica e a porção do cilindro circunscrito limitada pelos mesmos planos têm a mesma área.

## Exemplo 2

Considere agora a função \(f(x)=\sqrt{x}\) no intervalo \([0,4]\) e gire seu gráfico em torno do eixo \(x\), obtendo o parabolóide cujo volume é dado pelo método dos discos. A derivada e o radicando são:

\[f'(x)=\frac{1}{2\sqrt{x}}\]
\[1+\big[f'(x)\big]^2=1+\frac{1}{4x}=\frac{4x+1}{4x}\]

O fator \(\sqrt{x}\) da ordenada cancela o denominador do radical, e o integrando se reduz à raiz quadrada de uma função linear:

\[f(x)\sqrt{1+\big[f'(x)\big]^2}=\sqrt{x}\cdot\frac{\sqrt{4x+1}}{2\sqrt{x}}=\sqrt{x+\frac{1}{4}}\]

Calculando a integral, que é novamente imediata, obtemos:

\[
\begin{align}
S &= 2\pi\int_0^4\sqrt{x+\frac{1}{4}} \ dx \\[6pt]
  &= 2\pi\cdot\frac{2}{3}\left[\left(x+\frac{1}{4}\right)^{3/2}\right]_0^4 \\[6pt]
  &= \frac{4\pi}{3}\left(\left(\frac{17}{4}\right)^{3/2}-\left(\frac{1}{4}\right)^{3/2}\right) \\[6pt]
  &= \frac{4\pi}{3}\cdot\frac{17\sqrt{17}-1}{8} \\[6pt]
  &= \frac{\pi}{6}\big(17\sqrt{17}-1\big)
\end{align}
\]

A área da superfície é igual a \(\pi(17\sqrt{17}-1)/6.\) A derivada de \(f\) não é limitada em uma vizinhança à direita da origem, de modo que \(f\) não é de classe \(C^1\) no intervalo fechado, mas o integrando definido em \((0,4]\) admite uma extensão contínua a \([0,4]\) porque o fator \(f(x)\) se anula na origem à mesma taxa com que o radical diverge. O valor da extensão na origem é \(1/2.\)

## Exemplo 3

Vejamos agora um arco da cicloide, que é descrita pelas seguintes equações paramétricas, com \(t\) variando em \([0,2\pi]\) e \(r\) o raio da circunferência:

\[x(t)=r(t-\sin t)\]
\[y(t)=r(1-\cos t)\]

Ao girar o arco em torno do eixo \(x\), reutilizamos o elemento de comprimento já obtido no cálculo do comprimento de arco:

\[\sqrt{\big[x'(t)\big]^2+\big[y'(t)\big]^2}=2r\sin\frac{t}{2}\]

A ordenada é reescrita com a identidade do arco metade como \(y(t)=2r\sin^2(t/2),\) e o integrando passa a conter apenas potências do seno de \(t/2\):

\[
\begin{align}
S &= 2\pi\int_0^{2\pi}2r\sin^2\frac{t}{2}\cdot2r\sin\frac{t}{2} \ dt \\[6pt]
  &= 8\pi r^2\int_0^{2\pi}\sin^3\frac{t}{2} \ dt \\[6pt]
  &= 16\pi r^2\int_0^{\pi}\sin^3u \ du
\end{align}
\]

O último passo é a substituição \(u=t/2,\) que transforma \(dt\) em \(2 \ du\) e divide os extremos pela metade. Lembre-se de que a integral de uma potência ímpar do seno é calculada isolando um fator e usando a identidade fundamental, e ela é igual a \(4/3\):

\[S=16\pi r^2\cdot\frac{4}{3}=\frac{64}{3}\pi r^2\]

> A área de uma superfície curva não pode, em geral, ser definida como o limite das áreas de poliedros inscritos. Mesmo quando o diâmetro das faces tende a zero, o limite pode depender da maneira como os poliedros são construídos, como mostra a lanterna de Schwarz para o cilindro. A aproximação por troncos de cone evita essa ambiguidade porque vincula a inclinação de cada elemento à corda correspondente da curva geratriz.

## Algumas considerações finais

Para encerrar, acrescentamos algumas observações que oferecem alguma orientação sobre o uso do que acabamos de mostrar.

+ A fórmula \((5)\) foi deduzida com \(f\) não negativa e de classe \(C^1\) em \([a,b],\) uma hipótese que torna o integrando contínuo. Como mostram os dois primeiros exemplos, esta é uma condição suficiente, mas não necessária. A fórmula permanece válida, por exemplo, se \(f\) é contínua em \([a,b],\) de classe \(C^1\) fora de um número finito de pontos e as integrais impróprias do integrando convergem.
+ Na segunda linha da tabela a condição \(a\geq0\) permite usar \(x\) como o raio. Se o gráfico cruza o eixo \(y\), o raio é \(|x|\) e dois pontos distintos geram a mesma circunferência apenas quando têm a mesma ordenada e abscissas opostas. Também para uma curva paramétrica é preciso verificar que a superfície não é percorrida mais de uma vez.
+ O método das seções transversais paralelas retorna o volume exato, mas as paredes laterais dos cilindros aproximantes formam uma superfície escalonada cuja área não converge, em geral, para a área de \(\Sigma.\) O volume de um sólido de revolução e a área de sua superfície exigem duas construções distintas.
+ Quando a integral em \((5)\) não tem primitiva elementar, o valor é determinado numericamente.
