# Continuidade de Lipschitz

Uma função de Lipschitz varia não mais rápido do que um múltiplo fixo da distância. Esse múltiplo é uma medida quantitativa de regularidade.

## A constante de Lipschitz

O menor \(L\) tal que \(|f(x)-f(y)| \le L|x-y|\) é a constante de Lipschitz. Para \(f(t) = 3t + 1\) ela é 3, e para \(\sin t\) ela é 1. Uma função diferenciável com derivada limitada é de Lipschitz com \(L\) igual ao supremo de \(|f'|\).

## Contração e continuidade absoluta

Uma função de Lipschitz é absolutamente contínua, logo é diferenciável quase em toda parte e é igual à integral de sua derivada. Quando \(L < 1\), a aplicação é uma contração, e a iteração converge para um ponto fixo: \(f(t) = (t+2)/3\) tem \(L = 1/3\), e iterando a partir de 0 obtém-se 0,666; 0,888; 0,962, aproximando-se de 1.

## Funções que falham

A raiz quadrada em \([0,1]\) não é de Lipschitz, porque \((\sqrt{x} - 0)/(x - 0) = 1/\sqrt{x}\) é ilimitada perto de 0. A função \(t^2\) em toda a reta também falha, pois a razão entre a variação e a distância cresce com os pontos. Em um intervalo limitado, \(t^2\) é de Lipschitz com constante \(2b\).

A continuidade de Lipschitz limita o quociente de diferenças sem exigir uma derivada, e é essa limitação que faz funcionar a iteração e a integração.
