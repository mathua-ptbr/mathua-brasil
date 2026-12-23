# Probabilidade total a partir de uma partição

A lei da probabilidade total calcula a probabilidade de um evento dividindo o espaço amostral em partes que não se sobrepõem e somando sua probabilidade dentro de cada parte, ponderada pelo tamanho dessa parte.

## Particionando o espaço amostral

Uma partição é uma coleção de eventos mutuamente exclusivos que, juntos, esgotam o espaço amostral. Duas máquinas particionam a produção se cada componente vem de exatamente uma delas. Se a máquina A produz 60 por cento da produção e a máquina B o restante, as partes carregam probabilidades 0,6 e 0,4.

## Ponderando cada parte

A regra é \(P(E) = P(E \mid A) P(A) + P(E \mid B) P(B)\), com um termo por parte. Cada termo é a probabilidade de chegar à parte e então observar o evento, o mesmo produto que um caminho de árvore usa. Os pesos somam 1, o que mantém o total como uma probabilidade.

## Um total resolvido

A máquina A produz 60 por cento dos componentes e 2 por cento de sua produção é defeituosa. A máquina B produz 40 por cento e 5 por cento é defeituosa. A probabilidade global de defeito é \((0,02)(0,6) + (0,05)(0,4) = 0,012 + 0,020 = 0,032\). A máquina A fornece 0,012 desse total, 37,5 por cento de todos os defeitos, apesar de sua taxa menor.

A lei converte uma pergunta sobre toda a população em uma pergunta por parte, o que geralmente é a única forma de obter a resposta.
