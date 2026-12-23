# Contagem pelo complemento

Quando os objetos que você quer são difíceis de descrever e os que você não quer são fáceis, conte o todo e subtraia. **Contagem pelo complemento** é a regra \(\lvert A \rvert = \lvert U \rvert - \lvert A^{c} \rvert\) para um universo \(U\) e um subconjunto \(A\).

## O movimento do complemento

O movimento só vale a pena quando o complemento é mais simples. "Quantas dessas cadeias contêm pelo menos um \(a\)?" obriga você a separar os casos de um \(a\), dois \(a\)'s e assim por diante; "quantas não contêm nenhum \(a\)?" é uma única multiplicação, porque cada posição fica restrita às outras letras.

Essa é a forma de toda contagem pelo complemento: a condição "pelo menos um" vira "nenhum", e "nenhum" é um único caso em vez de muitos.

## Pelo menos um

Considere cadeias de comprimento 4 sobre as três letras \(\{a, b, c\}\). Há \(3^4 = 81\) cadeias no total, e \(2^4 = 16\) delas usam apenas \(b\) e \(c\). Logo \(81 - 16 = 65\) contêm pelo menos um \(a\).

A subtração é exata porque os dois conjuntos particionam o universo: toda cadeia ou contém um \(a\) ou não contém. Não é preciso usar o princípio da inclusão-exclusão, e é isso que torna essa contagem mais barata do que contar diretamente os casos que se sobrepõem.

## Escolhendo o lado menor

A mesma regra se aplica a conjuntos em um problema de conjuntos: "quantos subconjuntos contêm pelo menos um destes dois elementos" fica mais fácil como o total menos os subconjuntos que não contêm nenhum dos dois. A contagem é \(2^n - 2^{n-2}\) quando os dois elementos são distintos.

Decidir qual lado contar é uma questão de julgamento, e o critério é qual lado tem menos restrições. O complemento geralmente vence quando a propriedade desejada é uma afirmação de existência e a indesejada é uma ausência.
