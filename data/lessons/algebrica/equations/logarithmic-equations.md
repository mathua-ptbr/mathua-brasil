> Conteúdo adaptado de [Algebrica](https://algebrica.org/logarithmic-equations/), CC BY-NC 4.0

# Equações logarítmicas

## Introdução

As equações logarítmicas são [equações](<../equations>) nas quais a incógnita aparece dentro de um [logaritmo](<../logarithms>). Para resolvê-las, é fundamental compreender as propriedades dos logaritmos e como estas podem ser aplicadas para isolar e determinar o valor da incógnita. Uma equação logarítmica tem a forma:

\[\log_af(x) = g(x) \]

  * \( a \) é a base do logaritmo e deve satisfazer a condição \( a \gt 0, a\neq 1 \)

  * \(f(x)\), o argumento do logaritmo, deve ser maior que zero. Isso porque a [função logarítmica](<../logarithmic-function/>) só está definida para [números](<../types-of-numbers>) positivos.


##### A resolução de equações logarítmicas depende de uma compreensão sólida das propriedades dos logaritmos, como as regras do produto, do quociente e da potência, que permitem simplificar expressões complexas e isolar a variável com mais facilidade.

## Como resolver equações logarítmicas

O processo de resolução de equações logarítmicas pode ser estruturado em quatro etapas fundamentais:

  * Determine o [domínio](<../determining-the-domain-of-a-function/>) das equações, garantindo que os argumentos de todas as expressões logarítmicas sejam maiores que 0 e lembrando que a base deve ser maior que 0 e diferente de 1. \[\log_af(x) = \begin{cases} a > 0 \\\\[0.6em] a \neq 1 \\\\[0.6em] f(x) > 0 \\\ \end{cases} \]

  * Aplique as [propriedades dos logaritmos](<../logarithms>), como as regras do produto, do quociente e da potência, para combinar e simplificar os termos logarítmicos. Esta etapa tem como objetivo reduzir a equação inicial a uma forma mais simples que permita isolar a variável.

  * Uma vez simplificada a equação, resolva para a variável eliminando os logaritmos. Isso geralmente envolve exponenciar ambos os lados da equação para remover as funções logarítmicas.

  * Substitua as soluções de volta na equação original para garantir que elas satisfaçam a equação. Verifique se todas as soluções estão dentro do domínio das funções logarítmicas originais.


##### Como observação final, note que as restrições de domínio identificadas na primeira etapa frequentemente levam naturalmente a condições adicionais sobre a variável. Um tratamento sistemático desses casos pode ser encontrado na seção dedicada às [inequações logarítmicas](<../logarithmic-inequalities/>), que complementa a resolução de equações logarítmicas.

## Formas simplificadas de equações logarítmicas

Uma vez que uma equação logarítmica é simplificada para uma forma adequada à resolução da variável, as seguintes estratégias podem ocorrer. A equação é reduzida à forma: \[\log_a f(x) = \log_a g(x) \] Neste caso, podemos usar o fato de que, quando dois logaritmos de mesma base são iguais, seus argumentos também devem ser iguais. Portanto, basta igualar os dois argumentos e resolver a equação resultante para a variável \( x \): \[f(x) = g(x) \]

##### Esta equivalência é válida apenas quando ambas as expressões logarítmicas estão definidas. Verifique sempre que \(f(x) > 0\), \(g(x) > 0\) e que a base satisfaz \(a > 0\) e \(a ≠ 1\) antes de igualar os argumentos.


A equação é reduzida à forma: \[\log_a f(x) = b \] Neste caso, como não é possível fazer mais simplificações, a solução exige usar a definição do logaritmo e converter para a forma exponencial, resultando em: \[f(x) = a^b \]


A equação é reduzida à forma \[\log_a^2(x+c) + \log_a(x+c) + k = 0 \] em que aparecem logaritmos elevados a uma certa potência \(n\), com a mesma base e o mesmo argumento. Neste caso, podemos usar uma substituição do tipo \(z = \log_a(x+c)\), obtendo: \(z^2 + z + k\). A equação é assim transformada em uma [equação do 2º grau](<../quadratic-equation>) ou em uma equação de grau \(n\), que pode ser resolvida usando a fórmula de Bhaskara ou o [método de Briot-Ruffini](<../ruffinis-rule>) para [polinômios](<../polynomials>) de grau \(n > 2\).

## Exemplo 1

Vamos resolver a equação logarítmica:

\[\log_3(2x + 1) = \log_3(x^2) \]


A primeira etapa é determinar o domínio das soluções válidas, garantindo que os argumentos dos logaritmos sejam positivos. Portanto, estabelecemos as condições:

\[2x + 1 > 0 \rightarrow x > -\frac{1}{2} \] \[x^2 > 0 \rightarrow x \neq 0 \]

| \[-\frac{1}{2}\]| \[0\]|   
---|---|---|---  
| | |   
| | |   
| | |   
  
Portanto, o domínio \(D\) é dado pelos seguintes intervalos:

\[\left(-\frac12, 0\right) \;\cup\; (0, +\infty) \]


Como os logaritmos têm a mesma base e estão na forma \( \log_a f(x) = \log_a g(x) \), podemos igualar os argumentos diretamente. Reorganizando os termos para um lado a fim de formar uma [equação do 2º grau](<../quadratic-equations>) na forma padrão, obtemos:

\[x^2-2x-1 = 0 \]

Podemos resolver usando a fórmula de Bhaskara:

\[x = \frac{-b \pm \sqrt{b^2-4ac}}{2a} \]

em que \( a = 1 \), \( b = -2 \) e \( c = -1 \). Substituindo esses valores, obtemos:

\begin{align*} x &= \frac{-(-2) \pm \sqrt{(-2)^2-4 \cdot 1 \cdot (-1)}}{2 \cdot 1} \\\\[0.6em] &= \frac{2 \pm \sqrt{4 + 4}}{2} \\\\[0.6em] &= \frac{2 \pm \sqrt{8}}{2} \\\\[0.6em] &= \frac{2 \pm 2\sqrt{2}}{2} \\\\[0.6em] &= 1 \pm \sqrt{2} \end{align*}


Agora vamos verificar se as soluções satisfazem o domínio:

  * \( x = 1 + \sqrt{2} \approx2{,}414 \; \) satisfaz \( x > -\dfrac{1}{2} \vee x \neq 0\)
  * \( x = 1-\sqrt{2} \approx −0{,}414 \; \) satisfaz \( x > -\dfrac{1}{2} \vee x \neq 0 \)


A solução da equação é:

\[x = 1 \pm \sqrt{2} \]
