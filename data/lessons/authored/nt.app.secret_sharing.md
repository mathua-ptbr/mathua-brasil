# Compartilhamento de segredo de Shamir

O compartilhamento de segredo divide um segredo em partes, de modo que qualquer limiar delas o reconstrua. O esquema de Shamir usa interpolação polinomial módulo um primo.

## O polinômio

Um polinômio aleatório de grau uma unidade menor que o limiar esconde o segredo em seu termo constante. Menos partes que o limiar deixam todo termo constante possível.

## Interpolação

Quaisquer partes em número igual ao limiar determinam o polinômio de forma única. A interpolação de Lagrange o calcula em zero sem recuperar os demais coeficientes.

## O primo

Toda a aritmética ocorre módulo um primo maior que o segredo e que os índices das partes. Os inversos existem porque todo resíduo não nulo é uma unidade.

Para verificar sua compreensão, escolha o grau, tome partes em número igual ao limiar e escolha um primo grande.

O compartilhamento de Shamir é interpolação disfarçada, e o limiar é exatamente o número de pontos que determina um polinômio.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
