# Conjuntos abertos e fechados

Dentro de um espaço métrico \((X,d)\), as regiões mais importantes são descritas por distâncias a um ponto escolhido.

## Conjuntos abertos

Um conjunto \(U \subseteq X\) é **aberto** quando todo ponto de \(U\) está cercado por uma pequena bola que ainda cabe dentro de \(U\). Formalmente: para todo \(x \in U\) existe um \(\varepsilon > 0\) tal que todos os pontos a uma distância \(\varepsilon\) de \(x\) também pertencem a \(U\). Um intervalo como \((0,1)\) na reta real é aberto: desloque qualquer ponto um pouco e você continua dentro dele, enquanto \([0,1]\) não é, pois nenhuma bola em torno do extremo 0 evita os números negativos.

## Conjuntos fechados

Um conjunto \(F\subseteq X\) é **fechado** quando seu complemento \(X \setminus F\) é aberto. Conjuntos fechados contêm todos os seus pontos de acumulação: sequências tomadas de \([0,1]\) só podem convergir para pontos dentro de \([0,1]\).

## Propriedades

Dois fatos úteis decorrem imediatamente das definições. Primeiro, um conjunto pode ser ao mesmo tempo aberto e fechado (em um espaço discreto, todo conjunto é), ou nenhum dos dois: "aberto" e "fechado" não são opostos. Segundo, uniões arbitrárias de conjuntos abertos são abertas, e interseções finitas de conjuntos fechados são fechadas; essas duas regras estruturais são o que faz a topologia funcionar.
