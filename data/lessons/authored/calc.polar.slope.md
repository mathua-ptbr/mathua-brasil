# A inclinação de uma curva polar

## A derivada na forma polar

Uma curva polar tem \(x = r\cos\theta\) e \(y = r\sin\theta\) com \(r\) uma função do ângulo, de modo que é uma curva parametrizada disfarçada. Derivando ambas e dividindo, obtém-se

\[
\frac{dy}{dx} = \frac{r'\sin\theta + r\cos\theta}{r'\cos\theta - r\sin\theta}.
\]

Não vale a pena memorizar a fórmula como fórmula: vale a pena reconhecer que a curva é parametrizada e que as derivadas são as duas do quociente.

## Onde ela se simplifica

Para uma circunferência o raio é constante, então \(r' = 0\) e a inclinação se reduz a \(-\cot\theta\), que é a reta tangente a uma circunferência no ponto que o ângulo \(\theta\) mede. Esse caso especial é uma boa verificação da fórmula geral, já que a geometria de uma circunferência é conhecida de forma independente.

Em um ponto onde o denominador se anula, a razão é indefinida, o que corresponde a uma reta tangente vertical: a mesma falha que a forma paramétrica apresenta, e a resposta honesta nesse caso.

## Verificando com a geometria

Toda derivada polar pode ser verificada desenhando o ponto e perguntando para onde a curva está indo. Uma inclinação de \(-1\) a 45 graus diz que a reta tangente desce e vai para a direita, que é o que a reta tangente de uma circunferência faz nesse ponto.

Vale a pena fazer essa verificação porque os dois termos do quociente são fáceis de transpor, e o desenho detecta o erro em um segundo.
