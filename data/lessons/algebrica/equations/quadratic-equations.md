# Equações do 2º grau

![Gráfico de uma equação do 2º grau](svg/quadratic-equations.svg)

## Introdução

Uma equação do 2º grau é uma equação polinomial de segundo grau
em uma variável. Sua forma geral é a seguinte:

\[ ax^2 + bx + c = 0 \]

em que \(a\), \(b\) e \(c\) são coeficientes reais, \(x\) é a incógnita e \(a \neq 0\).

- Os coeficientes \(a\), \(b\) e \(c\) são constantes.
- \(x\) representa a variável.
- \(a\) é o coeficiente do termo quadrático \(x^2\), \(b\) o coeficiente do termo linear \(x\) e \(c\) o termo constante.
- Quando \(a = 0\), a equação se reduz à equação do 1º grau \(bx + c = 0\). Se \(b = 0\) também, a equação se torna constante e pode não ter solução ou ter infinitas soluções, dependendo de \(c \neq 0\) ou \(c = 0\).

As equações do 2º grau são o caso mais simples das equações trinomiais, que têm a forma geral:

\[ ax^{2n} + bx^{n} + c = 0 \]

Fazendo \(n = 1\), recupera-se a forma geral do 2º grau \(ax^2 + bx + c = 0.\) Para \(n \geq 2\), a equação pode ser reduzida a uma equação do 2º grau na variável auxiliar \(y = x^n\) e resolvida com as mesmas técnicas.

## Interpretação geométrica

A equação \(y = ax^2 + bx + c\), com \(a \neq 0\), representa uma parábola no plano definido pelas variáveis \(x\) e \(y\).

![Img. 1](quadratic-equations.svg)

Quando o coeficiente \(a > 0\), a parábola tem concavidade para cima e o vértice é um ponto de mínimo da função. Quando \(a < 0\), ela tem concavidade para baixo e o vértice é um ponto de máximo.

As soluções reais da equação \(ax^2 + bx + c = 0\) correspondem aos pontos em que a parábola intersecta o eixo \(x\). O sinal do discriminante \(\Delta = b^2 - 4ac\) controla essa configuração:

+ Para \(\Delta > 0\), a parábola cruza o eixo em dois pontos distintos.
+ Para \(\Delta = 0\), ela é tangente ao eixo.
+ Para \(\Delta < 0\), ela não intersecta o eixo e a equação não tem soluções reais.

> A condição \(a \neq 0\) garante que a equação descreve uma curva parabólica, e não uma equação do 1º grau.

## Métodos de resolução

Uma equação do 2º grau é incompleta quando o
coeficiente \(b\) ou \(c\) é igual a zero. Nesse caso, a equação assume uma forma mais simples e pode ser resolvida diretamente, sem aplicar a fórmula geral. O primeiro passo para resolver uma equação do 2º grau é reescrevê-la na forma geral:

\[ax^2 + bx + c = 0\]

Essa forma permite identificar os coeficientes e calcular o discriminante \(\Delta = b^2 - 4ac\). O discriminante determina a natureza das soluções:

+ Duas raízes reais distintas quando \(\Delta > 0\).
+ Uma raiz real de multiplicidade dois quando \(\Delta = 0\).
+ Um par de raízes complexas conjugadas quando \(\Delta < 0\).

O método mais geral de resolução é a fórmula de Bhaskara.
Em alguns casos, porém, a fatoração ou o completamento de quadrados podem oferecer um caminho mais direto para a solução.

O teorema fundamental da álgebra garante que uma equação do 2º grau tem exatamente duas raízes em \(\mathbb{C}\), contadas com multiplicidade. As raízes são ambas reais quando \(\Delta \geq 0\), e formam um par de complexos conjugados quando \(\Delta < 0\).

## Fórmula de Bhaskara

 Dada uma equação do 2º grau na forma geral \(ax^2+bx+c = 0\), a fórmula de Bhaskara é:

\[ x_{1,2} = \frac{{-b \pm \sqrt{{b^2 - 4ac}}}}{{2a}} \]

+ \(a\), \(b\), \(c\) são coeficientes reais e \(a \neq 0\).
+ O símbolo \(\pm\) reflete a existência de duas soluções, correspondentes aos dois sinais.
+ Uma equação do 2º grau tem exatamente duas raízes em \(\mathbb{C}\), contadas com multiplicidade.
+ Pelas relações de Girard, as raízes satisfazem \(x_1 + x_2 = -b/a\) e \(x_1 \cdot x_2 = c/a\).

Uma outra propriedade do discriminante é a seguinte:

\[ \Delta = a^2(x_1 - x_2)^2 \]

Essa identidade mostra diretamente que \(\Delta \geq 0\) quando as raízes são reais, e que
\(\Delta = 0\) se e somente se as duas raízes coincidem.

>Quando o discriminante é negativo, as soluções são complexas. O verbete dedicado às equações do 2º grau com soluções complexas cobre esse caso por completo.

## Fatoração

Uma equação do 2º grau pode ser fatorada na seguinte forma:

\[ ax^2 + bx + c = 0 \quad \Longleftrightarrow \quad a(x - x_1)(x - x_2) = 0 \]

em que \(x_1\) e \(x_2\) são as raízes da equação. Pelas relações de Girard, as raízes satisfazem as seguintes relações:

\[ x_1 + x_2 = -\frac{b}{a}\]
\[ x_1 \cdot x_2 = \frac{c}{a} \]

Esse método é eficaz quando as raízes podem ser identificadas por inspeção ou por simples
tentativa, mas se torna impraticável para equações com raízes irracionais ou complexas, nas quais a
fórmula de Bhaskara é preferível.

## Como resolver uma equação do 2º grau

+ Reescreva a equação na forma geral: \( ax^2 + bx + c = 0 \).  
+ Calcule o discriminante: \( \Delta = b^2 - 4ac \).  
+ Use a fórmula de Bhaskara:  
   \[
   x = \frac{-b \pm \sqrt{\Delta}}{2a}
   \]  
+ Simplifique o resultado.  
+ Se \( \Delta \geq 0 \), as soluções são reais; se \( \Delta < 0 \), as soluções são complexas conjugadas.

> A fórmula de Bhaskara é o método universal, mas nem sempre o mais eficiente. Quando a equação é incompleta ou admite uma fatoração óbvia, as raízes podem muitas vezes ser obtidas mais rapidamente por inspeção direta.

## Equações do 2º grau com parâmetros

Uma extensão natural do estudo das equações do 2º grau é considerar o caso em que os coeficientes não são números fixos, mas dependem de um parâmetro externo. Nesse contexto, falamos de equações do 2º grau com um parâmetro,
também chamadas de equações literais do 2º grau, que assumem a forma:

\[ a(k)\\,x^2 + b(k)\\,x + c(k) = 0, \quad a(k) \neq 0 \]

Variar o parâmetro \(k\) altera a equação e, consequentemente, a natureza de suas soluções. A análise se apoia no discriminante:

\[ \Delta(k) = b(k)^2 - 4\\,a(k)\\,c(k) \]

que, exatamente como no caso clássico, determina se a equação admite duas
soluções reais distintas, uma solução repetida ou um par de soluções complexas conjugadas.

## Fluxograma

- `Equação do 2º grau a resolver`
  - **SE** \( a = 0 \)
    - _reduzir a uma equação do 1º grau_
      o coeficiente principal se anula, então a equação deixa de ser do 2º grau: \( bx + c = 0 \)
    - _resolver diretamente_
      \[x = -\frac{c}{b}\]
  - `SENÃO SE` \( b = 0 \) e \( c = 0 \)
    - _a equação se reduz a \( ax^2 = 0 \)_, 
      tanto o termo linear quanto o termo constante se anulam, restando um quadrado perfeito
    - _concluir_ que \( x = 0 \) é uma raiz dupla
  - `SENÃO SE` \( b = 0 \) e \( c \neq 0 \)
    - _a equação se reduz a \( ax^2 + c = 0 \)_, 
      o termo linear se anula; a equação é uma equação pura do 2º grau em \( x^2 \)
    - _resolver para \( x^2 \)_, 
      \[x^2 = -\frac{c}{a}\]
    - **SE** \( -c/a < 0 \)
      - _sem soluções reais_, 
        o lado direito é negativo, então nenhum número real satisfaz a equação
    - `SENÃO`
      - _duas soluções reais_, 
        \[x = \pm\sqrt{-\frac{c}{a}}\]
  - `SENÃO SE` \( c = 0 \)
    - _colocar \( x \) em evidência_, 
      o termo constante se anula, então \( x \) é um fator comum imediato: \( x(ax + b) = 0 \)
    - _duas soluções_, 
      \[x = 0 \qquad x = -\frac{b}{a}\]
  - `SENÃO SE` a equação é facilmente fatorável
    - _procurar dois números \( p \) e \( q \) tais que_, 
      \[p + q = b \qquad p \cdot q = ac\]
    - _reescrever e fatorar_, 
      se tais números existirem, o trinômio se decompõe de forma limpa: \( ax^2 + bx + c = a(x - r_1)(x - r_2) \)
    - _ler as raízes_ \( x = r_1 \) e \( x = r_2 \)
  - `SENÃO`
    - _calcular o discriminante_, 
      quando nenhum atalho se aplica, a fórmula de Bhaskara é o método geral: \( \Delta = b^2 - 4ac \)
    - **SE** \( \Delta < 0 \)
      - _sem soluções reais_, 
        a raiz quadrada de um número negativo não é real; a equação tem duas raízes complexas conjugadas
    - **SE** \( \Delta = 0 \)
      - _uma solução real_ (raiz dupla), 
        as duas raízes coincidem; a parábola é tangente ao eixo \( x \)
        \[x = -\frac{b}{2a}\]
    - **SE** \( \Delta > 0 \)
      - _duas soluções reais distintas_, 
        a parábola cruza o eixo \( x \) em dois pontos separados
        \[x = \frac{-b \pm \sqrt{\Delta}}{2a}\]
