# Método de Horner e raízes de polinômios

**Método de Horner:** calcular o valor de um polinômio por multiplicação encaixada, do coeficiente de maior grau para baixo, usando uma multiplicação e uma adição por termo.

## Multiplicação encaixada

Escrever o polinômio na forma encaixada coloca as potências de x em evidência, de modo que cada passo multiplica o total acumulado por x e soma o próximo coeficiente. Começando pelo coeficiente líder e descendo, calcula-se o valor do polinômio com o menor número possível de operações. O mesmo esquema, lido como divisão sintética, também fornece o valor da derivada.

## Resolvido: uma avaliação simples

O polinômio com coeficientes um, dois e três, lidos do termo constante para cima, é um mais dois x mais três x ao quadrado. Calculado em dois por encaixe, o esquema forma três, depois três vezes dois mais dois é oito, depois oito vezes dois mais um é dezessete. A substituição direta dá o mesmo dezessete com mais multiplicações.

## Da avaliação às raízes

O esquema de Horner é o motor da divisão sintética, que reduz o grau de um polinômio quando uma raiz é conhecida. O método de Newton para polinômios usa Horner para obter tanto o valor quanto a derivada de forma barata a cada passo. É por isso que a determinação de raízes de polinômios é rápida na prática: cada passo de Newton custa apenas um par de passagens encaixadas.
