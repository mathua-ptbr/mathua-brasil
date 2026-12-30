# Tamanhos de passo adaptativos

O Adagrad divide o passo de cada coordenada pela raiz quadrada dos gradientes quadrados acumulados. Coordenadas usadas com frequência desaceleram.

## O acumulador

O acumulador soma o quadrado de cada coordenada do gradiente. O passo de uma coordenada é o passo base vezes o gradiente dividido pela raiz quadrada do acumulador.

## O efeito

Uma coordenada com um histórico grande dá passos pequenos, o que é adequado para características esparsas. O acumulador só cresce, então o passo acaba se tornando muito pequeno.

## Um caso escalar

Em uma dimensão, o passo acumulado após muitos gradientes iguais é o passo base dividido pela raiz quadrada da contagem. Isso é um cronograma decrescente produzido automaticamente.

Para verificar seu entendimento, atualize o acumulador, explique uma coordenada desacelerada e tome gradientes iguais.

O Adagrad é um tamanho de passo por coordenada aprendido a partir do histórico do gradiente.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
