# Deflação

A deflação remove um par autovalor-autovetor que já foi encontrado para que a iteração possa mirar o próximo. Cada deflação reduz a dimensão efetiva em uma unidade.

## Deflação simétrica

Para \(A\) simétrica, substituir \(A\) por \(A-\lambda vv^{T}\) deixa todos os outros pares autovalor-autovetor intactos quando \(v\) é um autovetor unitário. O autovalor encontrado torna-se zero.

## Deflação não simétrica

Uma matriz não simétrica pode ser deflacionada por uma modificação de posto um que preserva o espectro restante. A construção precisa tanto dos autovetores à esquerda quanto à direita.

## Uso na prática

A iteração por subespaços deflaciona um bloco inteiro de uma só vez. O custo de cada deflação é uma atualização de posto um, que é barata em comparação com outra resolução completa.

Para verificar seu entendimento, subtraia o termo de posto um, use vetores à esquerda e à direita e deflacione um bloco.

A deflação permite que uma única resolução produza uma sequência de pares autovalor-autovetor em vez de apenas um.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
