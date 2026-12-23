# A regra da adição para probabilidade

A regra da adição fornece a probabilidade de que pelo menos um de dois eventos ocorra, somando suas probabilidades e corrigindo os resultados contados duas vezes.

## A união de dois eventos

A união de A e B contém os resultados em A, em B ou em ambos. Sua probabilidade não é a soma das duas probabilidades, a menos que os eventos não possam ocorrer simultaneamente. Uma carta retirada de um baralho: uma carta de copas tem probabilidade \(13/52\) e uma carta com figura tem probabilidade \(12/52\). Somando, obtém-se 25 sobre 52, mas as três figuras de copas foram contadas duas vezes cada.

## Subtraindo a interseção

A regra corrigida é \(P(A \cup B) = P(A) + P(B) - P(A \cap B)\). O termo subtraído é a interseção. Para as cartas, a interseção contém 3, então a união tem probabilidade \((13 + 12 - 3)/52 = 22/52 = 11/26\). Quando os eventos são mutuamente exclusivos, a interseção é vazia e a simples adição está correta.

## Uma união resolvida

Em uma pesquisa com 200 domicílios, 120 possuem carro, 70 possuem bicicleta e 40 possuem ambos. A união é \(120 + 70 - 40 = 150\) domicílios, então um domicílio escolhido ao acaso possui pelo menos um dos dois com probabilidade \(150/200 = 0,75\). Sem a subtração, a contagem seria 190, implicando que apenas 10 não possuem nenhum dos dois, quando a contagem verdadeira é 50.

A regra é uma afirmação sobre conjuntos; desenhar as duas regiões sobrepostas mantém a correção no lugar certo.
