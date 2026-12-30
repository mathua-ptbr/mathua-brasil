# Existência e Unicidade de Soluções

Um problema de valor inicial pede uma solução que passa por um ponto dado. O teorema de existência e unicidade fornece condições sob as quais essa solução tem existência garantida e é a única nas proximidades do ponto.

## O teorema de existência e unicidade

Considere $y' = f(x,y)$ com $y(x_0) = y_0$. Suponha que $f$ e $\partial f/\partial y$ sejam contínuas em um retângulo que contém $(x_0,y_0)$. Então existe um intervalo em torno de $x_0$ no qual uma solução existe, e a solução é única nesse intervalo.

## Verificando a continuidade

Verifique ambas as funções no ponto inicial e em um pequeno retângulo em torno dele. Para $y' = \sqrt{y-a}$ com $y_0 > a$, o lado direito é contínuo nas proximidades do ponto. Sua derivada parcial em relação a $y$ é $1/(2\sqrt{y-a})$, que também é contínua quando $y > a$. Se $y_0 = a$, a derivada parcial não está definida, então o teorema não fornece conclusão.

## Quando o teorema não se aplica

A falha das hipóteses não prova que uma solução deixa de existir ou que ela não é única. Significa apenas que o teorema não pode decidir a questão. Para $y' = \sqrt{y}$ com $y(0)=0$, o lado direito é contínuo, mas sua derivada parcial em relação a $y$ não é contínua no ponto inicial. Ainda assim existem soluções, e a unicidade exige um argumento separado.
