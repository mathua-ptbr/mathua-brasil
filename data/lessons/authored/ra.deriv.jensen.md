# Desigualdade de Jensen

A desigualdade de Jensen diz que uma função convexa de uma média é, no máximo, igual à média dos valores. É a consequência mais usada da convexidade.

## A forma finita

Para pesos \(\lambda_i \ge 0\) que somam 1 e uma função convexa \(f\), \(\sum \lambda_i f(x_i) \ge f\left(\sum \lambda_i x_i\right)\). Tome \(f(t) = t^2\) com pesos \(1/4\) em 1 e \(3/4\) em 3. O lado esquerdo é 7 e o lado direito é 6,25.

## Pesos e esperanças

Os pesos são uma distribuição de probabilidade sobre um número finito de pontos, então a desigualdade se escreve \(E[f(X)] \ge f(E[X])\). Para \(f(t) = e^t\) com pesos iguais em 0 e \(\ln 4\), a média dos valores é 2,5 e \(e\) da média é 2. A exponencial de uma média é menor que a média das exponenciais.

## Casos de igualdade

A igualdade vale quando todos os \(x_i\) com peso positivo são iguais, ou quando \(f\) é afim no intervalo que eles geram. Para o caso estrito \(f(t) = t^2\) e os pontos 1 e 3, a igualdade exigiria \(7 = 6,25\), o que é falso. Para a função afim \(f(t) = 2t + 1\), os dois lados coincidem em 6 sobre os mesmos dados.

A desigualdade de Jensen converte uma média dentro de uma função convexa em uma cota fora dela, e o caso de igualdade diz quando nada se perde.
