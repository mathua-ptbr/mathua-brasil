# O erro na aproximação linear

Uma aproximação linear deixa um erro controlado pela segunda derivada. A cota é metade da curvatura vezes o quadrado da distância ao ponto base.

## A cota

Se \(|f''|\le M\) e o passo é \(d\), o erro é no máximo \(Md^{2}/2\). O quadrado é o motivo pelo qual uma aproximação linear é boa perto do ponto base e ruim longe dele.

## A curvatura

Dobrar a cota da segunda derivada dobra a cota do erro. A curvatura entra linearmente, enquanto o passo entra quadraticamente.

## Escalando o passo

Multiplicar o passo por \(k\) multiplica a cota do erro por \(k^{2}\). Um passo duas vezes maior pode estar quatro vezes mais errado, o que é o aviso prático por trás da fórmula.

Para verificar seu entendimento, leia a cota da curvatura, dobre a cota e escale o passo.

O erro linear é limitado por metade da curvatura vezes o passo ao quadrado.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com números menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem das operações, não uma aproximação.
