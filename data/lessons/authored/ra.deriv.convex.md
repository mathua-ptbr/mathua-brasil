# Funções convexas

Uma função convexa fica abaixo de toda corda que une dois de seus pontos. A condição é local na forma, mas global na consequência.

## A condição da corda

Para \(x < y\) e \(0 < \lambda < 1\), a convexidade diz que \(f(\lambda x + (1-\lambda)y) \le \lambda f(x) + (1-\lambda) f(y)\). Para \(f(t) = t^2\) com \(x = 0\) e \(y = 2\) no ponto médio, o lado esquerdo é 1 e o lado direito é 2. A parábola fica abaixo de sua corda.

## Derivadas e monotonicidade

Uma função convexa diferenciável tem derivada crescente. Para \(t^2\), a derivada \(2t\) cresce em toda parte. A reta tangente em qualquer ponto fica abaixo do gráfico, logo \(f(y) \ge f(x) + f'(x)(y-x)\). Em \(x = 1\), isso se lê \(y^2 \ge 1 + 2(y-1)\), que é \((y-1)^2 \ge 0\).

## Desigualdade de Jensen

Fazendo a média da condição da corda, obtém-se que \(f\) de uma média ponderada é no máximo a média ponderada dos valores. Com pesos \(1/4\) e \(3/4\) sobre 1 e 3, a média é 2,5, e \(6,25 \le 7\). A desigualdade é a forma prática da convexidade em probabilidade e em otimização.

A convexidade é uma comparação entre uma função e suas cordas, e essa comparação produz tanto derivadas monótonas quanto a desigualdade de Jensen.
