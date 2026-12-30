# O Método da Falsa Posição

**Falsa posição:** como o método da secante, mas o novo ponto é escolhido de modo a manter a raiz entre extremos, de modo que a convergência é garantida e frequentemente mais rápida que a bissecção.

## Interpolação dentro de um intervalo

A falsa posição começa com dois pontos cujos valores da função têm sinais opostos. Toma-se a interseção da reta que os une como ponto de teste e, em seguida, mantém-se a metade do intervalo que ainda contém a mudança de sinal. A interpolação usa os tamanhos dos valores da função, ao contrário da bissecção, que os ignora.

## Resolvido: por que pode ser lento

Se a função for muito curva, o ponto interpolado pode ficar muito próximo de um dos extremos, de modo que esse extremo quase não se move por muitas iterações enquanto o outro se aproxima lentamente da raiz. O intervalo permanece válido, mas um dos lados pode demorar muito para fechar. O método, portanto, é confiável, mas pode estagnar quando a curva está longe de uma reta.

## Comparado com seus primos

A bissecção converge linearmente, mas ignora os valores da função; a falsa posição os utiliza e geralmente a supera. O método da secante também os utiliza, mas abandona o intervalo, ganhando velocidade e perdendo a garantia. Newton é ainda mais rápido, mas precisa da derivada. Cada método troca uma garantia por velocidade, e a falsa posição fica no meio.
