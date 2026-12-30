# Soluções básicas viáveis

Uma solução básica vem da escolha de um conjunto de colunas como base, igualando as demais a zero e resolvendo o sistema quadrado resultante. Ela é básica viável quando os valores encontrados são não negativos. Os vértices da região viável de um programa linear são exatamente suas soluções básicas viáveis, e é por isso que o método simplex visita apenas esses pontos.

## Encontrando uma solução básica

Escolha tantas colunas quantas forem as linhas, exija que sejam linearmente independentes e resolva o sistema quadrado com as demais variáveis iguais a zero. A solução é um ponto em que as restrições escolhidas estão ativas. Uma base diferente fornece um ponto diferente, e enumerar bases enumera candidatos.

## Testando a viabilidade

Verifique que toda variável básica encontrada é não negativa e que as variáveis não básicas são zero. Um valor negativo significa que a base não é viável, ainda que resolva as equações. A viabilidade é uma verificação separada da resolução, e esquecê-la é o erro mais comum no cálculo manual.

## Contando as bases possíveis

O número de maneiras de escolher tantas colunas quantas forem as linhas da matriz completa é um coeficiente binomial. Para um modelo pequeno, essa contagem é um número concreto, e isso explica por que a enumeração é impraticável além de poucas variáveis. O método simplex evita a enumeração ao se mover entre bases adjacentes.

As soluções básicas viáveis conectam a álgebra linear à geometria. Cada uma delas é um vértice, e o vértice ótimo está entre elas, o que constitui a busca finita que o método simplex organiza.
