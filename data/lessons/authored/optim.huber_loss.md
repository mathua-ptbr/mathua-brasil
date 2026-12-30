# A perda de Huber

A perda de Huber é quadrática perto de zero e linear nas caudas. Ela mantém a suavidade dos mínimos quadrados enquanto limita a influência de um valor atípico.

## Quadrática perto de zero

Dentro do limiar, a perda é metade do resíduo ao quadrado. Erros pequenos são tratados exatamente como os mínimos quadrados os tratam.

## Linear na cauda

Fora do limiar, a perda cresce linearmente e sua derivada é constante. Um resíduo grande não pode mais dominar o gradiente.

## O ponto de transição

O limiar é onde as duas partes se encontram com o mesmo valor e a mesma inclinação. A diferenciabilidade nesse ponto é o que torna a perda fácil de otimizar.

Para verificar seu entendimento, calcule o resíduo, verifique o tamanho do resíduo e defina o limiar.

A perda é convexa e duas vezes diferenciável, exceto no limiar, onde a segunda derivada dá um salto. O salto é inofensivo para métodos de gradiente.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
