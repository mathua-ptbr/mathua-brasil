# Condição de Slater

A condição de Slater exige um ponto que satisfaça toda desigualdade estritamente e toda igualdade exatamente. Para um problema convexo, ela garante a dualidade forte e a existência de multiplicadores. A condição diz respeito à geometria do conjunto viável, e não à função objetivo.

## Testando a viabilidade estrita

Substitua um ponto candidato em toda desigualdade e exija uma margem estrita; em seguida, verifique as igualdades exatamente. Um único ponto com todas as margens estritas é um certificado. Uma restrição afim pode ser satisfeita com igualdade em algumas formulações, o que relaxa a exigência para essa restrição.

## Decidindo se ela vale

Se o conjunto viável tem interior em relação às desigualdades, Slater vale. Se todo ponto viável torna alguma desigualdade ativa, ela falha. Uma falha comum é um conjunto viável que é um único ponto ou uma face de dimensão inferior, onde não existe margem estrita.

## Encontrando um ponto interior

Para um politopo, a média de seus vértices é interior quando o politopo tem dimensão plena. Para uma restrição de bola, o centro serve. Para conjuntos convexos gerais, um ponto interior pode ser encontrado maximizando a folga mínima, o que é, por si só, um pequeno problema de otimização.

A condição de Slater é a hipótese usual que torna a dualidade forte utilizável. Ela é geométrica, verificável e frequentemente satisfeita pelo ponto interior óbvio de um modelo.
