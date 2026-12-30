# Operadores proximais

Um operador proximal retorna o ponto que equilibra um pequeno passo sobre uma função com a proximidade a um ponto dado.

## A definição

O operador minimiza a função mais um sobre duas vezes um passo vezes a distância ao quadrado até a entrada. Ele existe mesmo quando a função não é diferenciável.

## Um exemplo quadrático

Para uma função quadrática, o operador é uma média ponderada da entrada e do minimizador. O passo decide o quanto o resultado se desloca.

## Por que ele ajuda

O operador trata a parte não suave de forma exata, de modo que a parte suave pode ser tratada separadamente. Essa é a base dos métodos de gradiente proximal.

Para verificar seu entendimento, escreva o objetivo proximal, aplique a fórmula e separe as partes suave e não suave.

Um operador proximal é uma pequena otimização resolvida exatamente dentro de uma iteração maior.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
