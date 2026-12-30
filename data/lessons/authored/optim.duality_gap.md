# A lacuna de dualidade

A lacuna de dualidade é a diferença entre um valor da função objetivo primal e um valor da função objetivo dual em um par viável. Ela é sempre não negativa e limita a subotimalidade de ambos. Uma lacuna pequena é o certificado de parada padrão em otimização convexa.

## Calculando uma lacuna

Calcule o valor da função objetivo primal em um ponto viável e a função dual em um vetor de multiplicadores dual-viável, depois subtraia. Valores absolutos são desnecessários porque o sinal é garantido. O resultado é um número em unidades da função objetivo, o que o torna diretamente comparável com uma tolerância.

## Testando uma regra de parada

Pare quando a lacuna ficar abaixo de uma tolerância. A lacuna limita o quanto o ótimo verdadeiro pode ser melhor que o ponto primal atual, então a tolerância tem um significado claro. Uma tolerância relativa divide a lacuna pela magnitude da função objetivo e é mais segura entre escalas.

## Comparando dois pares

Dois pares viáveis podem ser ordenados por suas lacunas, e a lacuna menor certifica um limite melhor. Os valores primais e os valores duais melhoram cada um em sua própria direção, então a comparação deve reportar ambos. Um par com lacuna menor, mas valor primal pior, ainda é um certificado melhor, não uma solução melhor.

A lacuna é o número que torna significativa a regra de parada de um solucionador. Ela converte uma afirmação abstrata de convergência em um limite de quão longe a resposta pode estar do ótimo.
