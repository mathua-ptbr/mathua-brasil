# Cotas de arrependimento para métodos adaptativos

Um método adaptativo pode ser analisado por meio do arrependimento em relação ao melhor comparador fixo. A cota separa o custo da escala do gradiente do custo do número de passos.

## A definição de arrependimento

O arrependimento é a perda acumulada do método menos a perda do melhor ponto fixo em retrospecto. Uma cota sublinear significa que o arrependimento médio tende a zero, de modo que o método se aproxima do melhor comparador.

## A cota adaptativa

A cota depende da raiz quadrada dos gradientes quadrados acumulados e da raiz quadrada do número de passos. Coordenadas com um histórico grande contribuem mais, e é por isso que o método se adequa a escalas desiguais.

## Interpretando a cota

Uma cota que cresce com a escala do gradiente explica por que os métodos adaptativos toleram dados mal escalonados. Ela também mostra o limite: o preço são fatores logarítmicos e uma dependência da norma do comparador.

Para verificar sua compreensão, some a diferença de perdas, use os quadrados acumulados e explique a tolerância à escala.

O arrependimento é a lente adequada para a otimização online e estocástica porque compara com a melhor escolha fixa, e não com uma solução que o método nunca vê.
