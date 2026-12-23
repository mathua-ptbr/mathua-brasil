# Limites de resíduo

Um limite de resíduo converte um resíduo computável em um limite para o erro. A conversão usa a inversa da matriz ou seu menor valor singular.

## Limite básico

A norma do erro é, no máximo, a norma da inversa multiplicada pela norma do resíduo. Isso decorre diretamente da multiplicação do resíduo pela inversa.

## Forma relativa

Dividindo pela norma da solução, obtém-se um limite de erro relativo em termos do resíduo relativo e do número de condição.

## Estabilidade reversa

Um solucionador reversamente estável torna o resíduo pequeno em relação aos dados. O limite, então, explica a precisão observada.

Para verificar seu entendimento, multiplique pela inversa, divida pela solução e limite o resíduo.

O resíduo é computável; o erro não é, e o limite é a ponte.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
