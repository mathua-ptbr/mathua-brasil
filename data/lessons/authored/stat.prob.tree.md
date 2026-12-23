# Diagramas de árvore de probabilidade

Um diagrama de árvore de probabilidade representa as etapas de um processo aleatório como ramos, com cada ramo rotulado pela probabilidade condicional daquela etapa dado o caminho percorrido até então.

## Ramos e caminhos

A primeira divisão cobre os resultados da primeira etapa. Cada divisão seguinte cobre uma etapa condicionada ao ramo do qual ela parte. Duas retiradas sem reposição de um saco com 5 fichas vermelhas e 3 azuis dão os primeiros ramos \(5/8\) e \(3/8\). Depois que uma ficha vermelha é retirada, a próxima vermelha tem probabilidade \(4/7\), enquanto depois de uma azul é \(5/7\).

## Multiplicando ao longo de um caminho

A probabilidade de um caminho completo é o produto das probabilidades de seus ramos. O caminho vermelha e depois vermelha tem probabilidade \((5/8)(4/7) = 20/56 = 5/14\). O caminho vermelha e depois azul tem \((5/8)(3/7) = 15/56\). Azul e depois vermelha dá o mesmo valor, porque ambas as ordens selecionam o mesmo par de fichas.

## Caminhos complementares

As probabilidades das folhas somam 1, o que serve como verificação e também como atalho. A probabilidade de pelo menos uma vermelha em duas retiradas é \(1 - (3/8)(2/7) = 1 - 6/56 = 50/56\). O caminho complementar, azul e depois azul, é mais econômico do que os três caminhos que ele substitui.

Vale a pena desenhar uma árvore sempre que um processo tiver duas ou três etapas, porque a figura mantém cada condição visível.
