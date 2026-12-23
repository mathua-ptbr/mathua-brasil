# Domínio de funções logarítmicas

Um logaritmo é definido apenas para argumentos positivos. O domínio de uma função logarítmica é, portanto, o conjunto de entradas que tornam seu argumento positivo, e encontrar esse conjunto é um problema de inequação antes de ser um problema de logaritmo.

## Um argumento deslocado

Para \(f(x) = \log_b(x - k)\), o argumento é \(x - k\). A condição é \(x - k > 0\), que se rearranja para \(x > k\). O domínio é o intervalo aberto \((k, \infty)\).

O extremo é excluído porque o argumento seria zero em \(x = k\), e o logaritmo de zero não é definido. O menor número inteiro no domínio é o primeiro inteiro estritamente maior que \(k\), que é \(k + 1\).

Um gráfico torna o deslocamento visível. A assíntota vertical de \(y = \log_b x\) em \(x = 0\) se desloca para \(x = k\), e a curva existe à direita dessa reta.

## Um argumento invertido

Para \(f(x) = \log_b(k - x)\), o argumento é \(k - x\). A condição é \(k - x > 0\), que se rearranja para \(x < k\). O domínio é \((-\infty, k)\), e o maior número inteiro nele é \(k - 1\).

O sentido da inequação se inverte porque o coeficiente de \(x\) é negativo. Dividir ou multiplicar uma inequação por um número negativo inverte seu sinal, e esquecer esse passo produz o complemento do domínio correto.

Aqui o gráfico se aproxima da assíntota pela esquerda. A curva existe apenas no lado em que o argumento é positivo.

## Um argumento quadrático

Quando o argumento é quadrático, o logaritmo é definido onde quer que o quadrático seja positivo. Para \(f(x) = \log_b(x^2 - k)\), a condição é \(x^2 > k\).

Se \(k\) é positivo, a solução é \(x < -\sqrt{k}\) ou \(x > \sqrt{k}\). O intervalo entre as duas raízes quadradas é excluído porque o quadrático é negativo ali.

O menor número inteiro positivo no domínio é o primeiro inteiro maior que \(\sqrt{k}\). Como a inequação é estrita, esse valor é \(\lfloor \sqrt{k} \rfloor + 1\). O mesmo raciocínio se aplica ao ramo negativo, em que o maior inteiro negativo é um a menos que \(-\sqrt{k}\).
