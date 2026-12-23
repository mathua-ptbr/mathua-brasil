# O teorema do resto

Dividir um polinômio por \(x-a\) parece uma divisão longa, mas o resto pode ser encontrado com uma única substituição. O teorema do resto diz que o resto é \(f(a)\), o valor do polinômio no número que anula o divisor.

## Calcular o valor em vez de dividir

O divisor \(x-a\) é zero quando \(x=a\). Substituir esse valor no polinômio fornece o resto diretamente. Para \(f(x)=x^3-2x+5\) dividido por \(x-2\), o resto é \(f(2)=8-4+5=9\).

Esse atalho importa porque a divisão longa é lenta e fácil de desalinhar. O teorema substitui uma coluna de aritmética por uma única avaliação. Ele funciona para qualquer grau e qualquer divisor da forma \(x-a\).

## Por que o teorema funciona

Escreva a divisão como \(f(x)=(x-a)q(x)+r\), em que \(q\) é o quociente e \(r\) é um resto constante. O resto tem grau menor que o divisor, então, para um divisor linear, ele é um número.

Faça \(x=a\). O fator \(x-a\) se anula, o termo do quociente desaparece e \(f(a)=r\). A identidade vale para todo \(x\), logo deve valer nesse valor em particular. Essa é toda a demonstração.

## Restos e raízes

Um resto zero significa que \(x-a\) divide o polinômio exatamente, então \(a\) é uma raiz. O teorema do resto, portanto, transforma o teste de raízes em uma avaliação: se \(f(a)=0\), o fator pertence à fatoração.

Um resto diferente de zero também é útil. Ele indica o quão longe o polinômio está de ser divisível naquele ponto. Na prática, o teorema é a maneira mais rápida de verificar um possível fator antes de partir para uma fatoração completa.
