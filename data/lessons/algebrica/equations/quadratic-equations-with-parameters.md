> Conteúdo adaptado de [Algebrica](https://algebrica.org/quadratic-equations-with-parameters/), CC BY-NC 4.0

Conceito

A estrutura do verbete é mostrada no mapa conceitual, em que cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Fácil

0

Requer

0

Habilita

## Definição

As [equações do 2º grau](<../quadratic-equations/>) costumam ser apresentadas em sua forma clássica, em que todos os coeficientes são números reais fixos. A expressão padrão serve como modelo básico para toda equação do segundo grau: \[a x^{2} + b x + c = 0 \]

As ideias centrais por trás das equações do 2º grau estão intimamente ligadas à geometria da [parábola](<../parabola/>) e ao comportamento do [discriminante](<../quadratic-formula/>). Esses elementos determinam como o gráfico se curva, onde fica seu vértice e se a equação tem duas soluções reais, uma solução repetida ou um par de [raízes complexas](<../quadratic-equations-with-complex-solutions/>).

![](/diagrams/algebrica/quadratic-equations-params-6.png)

Em muitas situações, porém, os coeficientes não são constantes, mas dependem de uma quantidade externa que tratamos como parâmetro. Em vez de fixos, os números \( a \), \( b \) e \( c \) tornam-se funções de um parâmetro real \( k \). Uma equação do 2º grau parametrizada pode, portanto, ser escrita na forma mais geral:

\[a(k)\,x^{2} + b(k)\,x + c(k) = 0 \] \[a(k) \ne 0 \]

A condição \( a(k) \ne 0\) impede que a equação se reduza a uma [equação do 1º grau com parâmetros](<../linear-equations-with-parameters/>) quando o parâmetro varia, garantindo que ela mantenha a estrutura de uma equação do 2º grau para todos os valores admissíveis de \( k \).

###### Esta página concentra-se no caso quadrático. Para uma discussão mais ampla sobre equações paramétricas de diferentes graus, veja [equações com parâmetros](<../equations-with-parameters/>).

## O papel do discriminante

O discriminante permite compreender como as soluções de uma equação do 2º grau se comportam. Quando os coeficientes dependem de um parâmetro, essa ideia permanece a mesma, mas o próprio discriminante torna-se uma função desse parâmetro. Partindo dos coeficientes \( a(k) \), \( b(k) \) e \( c(k) \), obtemos:

\[\Delta(k) = b(k)^{2} - 4\,a(k)\,c(k) \]

Uma vez escrito dessa forma, o discriminante oferece um panorama do que acontece com as raízes para cada valor de \( k \). Seu sinal nos diz tudo o que precisamos:

  * Quando \( \Delta(k) > 0 \), a equação tem duas soluções reais distintas.
  * Quando \( \Delta(k) = 0 \), a equação tem uma solução real que aparece como raiz dupla.
  * Quando \( \Delta(k) < 0 \), a equação tem duas [soluções complexas conjugadas](<../quadratic-equations-with-complex-solutions/>).


## Exemplo 1

Vamos começar com um caso bem simples e observar a equação do 2º grau: \[x^{2} + kx + 1 = 0 \]

Este exemplo é útil porque cada coeficiente depende do parâmetro \( k \) de maneira direta:

\[a(k) = 1 \qquad b(k) = k \qquad c(k) = 1 \]

Antes de analisar as raízes, é útil recordar como o discriminante é definido no caso geral. Para uma equação do 2º grau na forma padrão, o discriminante é:

\[\Delta = b^{2} - 4ac \]

e seu sinal determina a natureza das soluções. Examinamos agora como o discriminante muda quando os coeficientes dependem do parâmetro \(k\). Substituindo \( a(k) \), \( b(k) \) e \( c(k) \) na mesma fórmula, obtemos:

\[\Delta(k) = b(k)^{2} - 4\,a(k)\,c(k) \]

A expressão se simplifica para:

\[\Delta(k) = k^{2} - 4 \]

Para entender quando existem soluções reais, estudamos a [inequação do 2º grau](<../quadratic-inequalities/>):

\[k^{2} - 4 \ge 0 \]

Resolvendo-a, obtemos dois intervalos separados:

\[k \le -2 \quad\text{ou}\quad k \ge 2 \]

Para esses valores do parâmetro, o discriminante é positivo e a equação do 2º grau tem duas raízes reais distintas. Nos pontos de fronteira \( k = \pm 2 \), o discriminante se anula e a equação se reduz a uma única solução repetida. Quando:

\[-2 < k < 2 \]

o discriminante é negativo, e a equação deixa de ter raízes reais. Em vez disso, ela produz um par de soluções complexas conjugadas. A tabela a seguir resume a [análise de sinais](<../sign-analysis-in-inequalities/>) das expressões \(k - 2\), \(k + 2\) e de seu produto, destacando como o sinal muda nos três intervalos determinados pelos pontos críticos \(k = -2\) e (k = 2).

| | \[-2 \]| \[2 \]  
---|---|---|---  
\( k - 2 > 0 \)| \( \boldsymbol{-} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
\( k + 2 > 0 \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)| \( \boldsymbol{+} \)  
\( (k - 2)(k + 2) > 0 \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
  

Sempre que as raízes forem reais, é útil ter uma expressão explícita para elas.  
Aplicando a fórmula de Bhaskara a esta família particular, as duas soluções reais podem ser escritas na forma fechada como

\[x = \frac{-k \pm \sqrt{k^{2} - 4}}{2} \]

Essa expressão mostra diretamente como cada raiz depende do parâmetro \(k\) e permite estudar como as soluções se deslocam ao longo da reta real à medida que \(k\) varia.

A partir da análise acima, os resultados finais são:

  * Se \( k < -2 \) ou \( k > 2 \), a equação tem duas soluções reais e distintas.
  * Se \( k = \pm 2 \), há uma solução real dupla.
  * Se \( -2 < k < 2 \), a equação tem duas soluções complexas conjugadas.


## Interpretação geométrica das mudanças no parâmetro

Fazendo referência à equação do 2º grau usada no exemplo 1, também é útil observar como o gráfico da parábola correspondente muda à medida que o parâmetro \(k\) varia. A cada valor de \(k\) podemos associar a [parábola](<../parabola/>):

\[y = x^{2} + kx + 1 \]

de modo que analisar as raízes equivale a estudar onde essa curva intersecta o eixo x. À medida que o parâmetro varia, toda a família de parábolas se desloca de maneira suave e previsível. Uma forma de descrever essa evolução é examinar o que acontece em três regimes-chave do parâmetro.


Quando \(|k|\) se torna muito grande (\(k \to +\infty\) ou \(k \to -\infty\)), o termo linear \(kx\) domina a expressão e as duas raízes se separam amplamente. Um argumento [assintótico](<../asymptotes/>) simples mostra que uma raiz tende a 0, enquanto a outra se comporta aproximadamente como \(-k\). Geometricamente, isso significa que os pontos de interseção se afastam: um permanece próximo da origem, enquanto o outro se desloca cada vez mais ao longo do eixo negativo. A parábola torna-se cada vez mais inclinada em aparência.


Nos valores críticos \(k = \pm 2\), o discriminante se anula. Isso corresponde ao momento em que a parábola toca o eixo x em exatamente um ponto. Nesses casos, o gráfico tem um único ponto de tangência, a equação tem uma raiz repetida e o vértice está precisamente sobre o eixo.


No intervalo \(-2 < k < 2\), o discriminante é negativo, então a equação não tem soluções reais. Do ponto de vista geométrico, isso significa que a parábola não intersecta o eixo x. Como o coeficiente principal é positivo, a parábola sempre abre para cima e, nessa região do parâmetro, o vértice está estritamente acima do eixo x. Como resultado, toda a curva permanece de um lado do eixo, refletindo o fato de que as soluções passam para o plano complexo.

## Exemplo 2

Consideremos agora um exemplo um pouco mais elaborado que o anterior. Observamos a equação do 2º grau dependente do parâmetro:

\[(a + 2)x^{2} + (3a - 1)x + (a - 4) = 0 a \neq -2 \]

em que a condição \(a \neq -2\) garante que o coeficiente de \(x^{2}\) não se anule, de modo que a expressão permaneça uma equação do 2º grau genuína para todo valor admissível do parâmetro. Nosso objetivo é determinar para quais valores de \(a\) a equação admite duas soluções reais distintas. Como de costume, isso depende do sinal do [discriminante](<../quadratic-formula/>). Para evitar confusão com o parâmetro \(a\), denotamos os coeficientes da presente equação do 2º grau por \(A\), \(B\), \(C\), de modo que a fórmula geral fica:

\[\Delta = B^{2} - 4AC \]

Substituímos os coeficientes da presente equação do 2º grau e obtemos:

\[\Delta(a) = (3a - 1)^{2} - 4(a + 2)(a - 4) \]


Expandindo as duas partes com apenas os passos intermediários essenciais, calculamos primeiro o quadrado:

\[(3a - 1)^{2} = 9a^{2} - 6a + 1 \]

Em seguida, o produto envolvendo os coeficientes quadrático e constante:

\[(a + 2)(a - 4) = a^{2} - 2a - 8 \]

Inserindo essas expressões de volta no discriminante e reduzindo os termos semelhantes, chegamos à forma simplificada

\[\Delta(a) = 5a^{2} + 2a + 33 \]


Esta é uma função quadrática de \(a\) com coeficiente principal positivo. Para entender se ela pode algum dia ser zero ou negativa, examinamos seu discriminante:

\[2^{2} - 4 \cdot 5 \cdot 33 = 4 - 660 < 0 \]

Como esse valor é negativo, a parábola associada a (5a^{2} + 2a + 33) nunca intersecta o eixo horizontal: ela permanece estritamente positiva para todos os valores reais de \(a\). Portanto:

\[\Delta(a) > 0 \quad \forall a \in \mathbb{R} \]

A equação tem duas soluções reais e distintas para todo valor real do parâmetro \(a\), exceto \(a = -2\), que deve ser excluído porque faria o coeficiente de \(x^{2}\) se anular e reduziria a expressão a uma equação do 1º grau.

## Exemplo 3

Considere a equação do 2º grau dependente do parâmetro:

\[x^{2} - (a - 4)x + (a^{2} - a) = 0 \]

em que \(a\) é um parâmetro real. Queremos determinar os valores de \(a\) para os quais o produto das duas soluções é estritamente menor que 2. Para uma equação do 2º grau geral da forma:

\[x^{2} + bx + c = 0 \]

o produto das soluções satisfaz a identidade \(x_{1}x_{2} = c\).

###### Essa identidade decorre da [forma fatorada](<../factoring-quadratic-equations/>) de uma equação do 2º grau mônica, em que \(x^{2} + bx + c = (x - x_{1})(x - x_{2})\). Ao expandir o produto, o termo constante aparece como \(x_{1}x_{2}\), o que explica por que o produto das soluções é igual a \(c\).


Neste caso, o termo constante é \(c = a^{2} - a\), e exigir que o produto das duas soluções seja menor que 2 se traduz na inequação:

\[a^{2} - a < 2 \]

Passando todos os termos para o lado esquerdo, obtemos a inequação:

\[a^{2} - a - 2 < 0 \]

O [polinômio](<../polynomials/>) do 2º grau à esquerda se fatora como

\[a^{2} - a - 2 = (a - 2)(a + 1) \]

Os pontos críticos são, portanto, (a = -1) e (a = 2). Para determinar onde a expressão é negativa, analisamos os sinais dos dois fatores.

| | \[-1\]| \[2\]  
---|---|---|---  
\( a - 2 > 0 \)| \( \boldsymbol{-} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
\( a + 1 > 0 \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)| \( \boldsymbol{+} \)  
\( (a - 2)(a + 1) < 0 \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
  

O quadro de sinais mostra que \((a - 2)(a + 1) < 0\) quando o parâmetro está entre as duas raízes:

\[-1 < a < 2 \]

O produto das soluções satisfaz \(x_{1}x_{2} < 2\) se e somente se \(-1 < a < 2.\)
