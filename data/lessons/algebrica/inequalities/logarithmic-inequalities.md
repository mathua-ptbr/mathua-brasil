> Conteúdo adaptado de [Algebrica](https://algebrica.org/logarithmic-inequalities/), CC BY-NC 4.0

## Introdução

As inequações logarítmicas são inequações que envolvem uma ou mais expressões [logarítmicas](<../logarithms>), nas quais a incógnita \(x\) aparece no argumento do logaritmo ou, em alguns casos, na própria base. Antes de enfrentar as inequações logarítmicas, é essencial ter um domínio sólido dos logaritmos, de suas propriedades fundamentais e dos métodos usuais usados para resolver [equações logarítmicas](<../logarithmic-inequalities/>), pois essas ferramentas são cruciais para abordar e resolver corretamente tais inequações.


As inequações logarítmicas podem ter a forma geral:

\[\log_af(x) \lesseqgtr \log_ag(x) \]

  * \(a\) é a base do logaritmo, com (a > 0) e \(a \neq 1.\)
  * \(f(x)\) e \(g(x)\) são expressões algébricas que dependem da variável \(x.\)
  * O símbolo \(\lesseqgtr\) denota uma das relações \(\le\), \(=\), ou \(\ge.\)


Além disso, para que a inequação esteja bem definida, as seguintes condições devem ser satisfeitas:

\[\begin{cases} f(x) > 0\\\\[0.6em] g(x) > 0\\\\[0.6em] \end{cases} \]


Uma inequação que contém uma expressão logarítmica na qual a variável incógnita não aparece nem no argumento nem na base do logaritmo não é uma inequação logarítmica. Em outras palavras, uma inequação como: \[\log_3(9) - 3x > 0 \] não é uma inequação logarítmica, pois o termo logarítmico é uma constante. Em contrapartida,  
\[\log_3(9x) - 3x > 0 \] é uma inequação logarítmica, porque a variável \(x\) aparece dentro do argumento do logaritmo e afeta diretamente seu domínio e seu comportamento.

## Como resolver inequações logarítmicas

O processo de resolução de inequações logarítmicas é geral, porém, para facilitar a explicação, consideremos a seguinte inequação: \[\log_a f(x) \ge \log_a g(x) \]

O procedimento pode ser estruturado em quatro passos fundamentais:

  * Determine o [domínio](<../determining-the-domain-of-a-function/>) da inequação impondo as condições de admissibilidade. Os argumentos de todas as expressões logarítmicas devem ser estritamente positivos, e a base deve satisfazer: \[\begin{cases} f(x) > 0 \\\\[0.6em] g(x) > 0 \\\\[0.6em] \end{cases} \]

  * A base deve satisfazer: \[\begin{cases} a > 0 \\\\[0.6em] a \neq 1 \\\\[0.6em] \end{cases} \]

  * Se \(a > 1\), a função logarítmica é [crescente](<../increasing-and-decreasing-functions/>) e a inequação preserva seu sentido quando os logaritmos são removidos.

  * Se \(0 < a < 1\), a função logarítmica é decrescente e o sentido da inequação deve ser invertido ao eliminar os logaritmos.

  * Use a monotonicidade da função logarítmica para remover os logaritmos e reduzir o problema a uma inequação algébrica equivalente envolvendo \(f(x)\) e \(g(x)\).

  * Resolva a inequação algébrica resultante e intersecte o conjunto solução com o domínio previamente determinado, descartando quaisquer valores que não satisfaçam as condições logarítmicas originais.


Para explicar o papel desempenhado pela base do logaritmo, recordemos o comportamento da [função logarítmica](<../logarithmic-function/>) quando \(0 < a < 1\). A partir de seu gráfico, observamos que a função é estritamente decrescente em todo o seu domínio, com uma assíntota vertical ao longo do eixo \(y\):

![Gráfico da função logarítmica com base entre zero e um.](/diagrams/algebrica/logharithm-5-1.png)

##### A curva tracejada representa a função logarítmica com base \(a > 1\). Nesse caso, a função é estritamente crescente. Em ambos os casos, quando \(x = 1\), o valor da função logarítmica é 0, e os gráficos se intersectam no ponto \((1,0)\).

## Exemplo 1

Considere a inequação logarítmica: \[\log_{\frac{1}{2}}(x + 3) \ge \log_{\frac{1}{2}}(2x - 1) \]

Começamos determinando o domínio da inequação. Os argumentos dos logaritmos devem ser estritamente positivos: \[\begin{cases} x + 3 > 0 \\\\[0.6em] 2x - 1 > 0 \end{cases} \]

Usando uma representação gráfica e considerando os intervalos solução das [inequações lineares](<../linear-inequalities/>) no sistema anterior, verificamos que sua interseção, que determina o domínio da inequação logarítmica, é dada precisamente por \(x > 1/2\).

| \[-3\]| \[\frac{1}{2}\]|   
---|---|---|---  
| | |   
| | |   
| | |   
| | |   
  
Portanto, o domínio \(D\) da inequação original é dado pelo seguinte intervalo: \[\left(-\frac{1}{2}, +\infty\right) \]


Em seguida, analisamos a base do logaritmo. Como a base satisfaz \[0 < \frac{1}{2} < 1 \] a função logarítmica é estritamente decrescente. Como consequência, ao remover os logaritmos, o sentido da inequação deve ser invertido. Portanto, a inequação dada: \[\log_{\frac{1}{2}}(x + 3) \ge \log_{\frac{1}{2}}(2x - 1) \] é equivalente a: \[x + 3 \le 2x - 1 \]


Agora resolvemos a inequação algébrica resultante: \[x + 3 \le 2x - 1 \quad \rightarrow \quad x \ge 4 \]

Por fim, intersectamos esse resultado com o domínio previamente determinado. Como o domínio exige \(x > \frac{1}{2}\), a condição \(x \ge 4\) é admissível.

Assim, o conjunto solução da inequação logarítmica é: \[x \ge 4 \]

## Exemplo 2

Considere a inequação logarítmica:

\[\log_{\frac{1}{2}}(x+1) > \log_2(2-x) \]

Começamos determinando o [domínio](<../determining-the-domain-of-a-function/>). Os argumentos dos logaritmos devem ser estritamente positivos, logo:

\[\begin{cases} x+1 > 0 \\\\[0.6em] 2-x > 0 \\\\[0.6em] \end{cases} \]

Usando uma representação gráfica e considerando os intervalos solução das inequações lineares no sistema anterior, verificamos que sua interseção é dada por \( -1 < x < 2\).

| \[-1\]| \[2\]|   
---|---|---|---  
| | |   
| | |   
| | |   
| | |   
  
Portanto, o domínio \(D\) da inequação original é dado pelo seguinte intervalo: \[(-1, 2) \]


Em seguida, reescrevemos o logaritmo de base \(\tfrac{1}{2}\) em termos da base 2. Como \(\tfrac{1}{2} = 2^{-1}\), temos \[\log_{\frac{1}{2}}(x+1) = \frac{\log_2(x+1)}{\log_2(\frac{1}{2})} = -\log_2(x+1) \]

Substituindo na inequação original, obtemos:

\[\log_2(x+1) < -\log_2(2-x) \]

Trazendo todos os termos logarítmicos para o mesmo lado e aplicando as propriedades dos logaritmos, obtemos: \[\log_2(x+1) + \log_2(2-x) < 0 \]

o que, pela propriedade da soma dos logaritmos, que afirma que a [soma de dois logaritmos](<../logarithms>) é igual ao logaritmo de seu produto, nos permite reescrever a expressão da seguinte forma:

\[\log_2!\bigl((x+1)(2-x)\bigr) < 0 \]

Como a função logarítmica de base \(2>1\) é estritamente crescente, essa inequação é equivalente a \[0 < (x+1)(2-x) < 1 \]

Dentro do domínio \((-1,2)\), o produto \((x+1)(2-x)\) é sempre positivo, então basta resolver:

\[(x+1)(2-x) < 1 \]

Expandindo e simplificando, obtemos \[x^2 - x - 1 > 0 \]

A [equação do 2º grau](<../quadratic-equations>) associada tem raízes: \[x = \frac{1 \pm \sqrt{5}}{2} \]

A inequação é satisfeita fora do intervalo determinado por essas raízes. Intersectando esse resultado com o domínio \((-1,2)\), obtemos finalmente o conjunto solução: \[-1 < x < \frac{1-\sqrt{5}}{2}\]
