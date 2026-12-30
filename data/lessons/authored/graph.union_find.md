# União e busca (Union-Find)

Uma estrutura de união e busca mantém uma partição de vértices sob operações de união. A união por tamanho mantém as árvores rasas e a busca retorna um representante.

## União por tamanho

Cada conjunto começa como um singleton de tamanho 1. Uma união anexa a raiz menor sob a raiz maior. O tamanho da nova raiz é a soma dos dois tamanhos. Isso mantém a profundidade logarítmica.

## Raízes

O representante de um conjunto é a raiz de sua árvore. A compressão de caminhos aponta cada vértice visitado diretamente para a raiz. Dois vértices estão no mesmo conjunto exatamente quando suas raízes são iguais.

## Tamanho da componente

O tamanho armazenado em uma raiz é o número de vértices em sua componente. Após todas as uniões, a raiz de um vértice alvo fornece a componente que o contém. O tamanho armazenado é a resposta.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto. A prática pede uma família de cada seção, de modo que os três movimentos permaneçam conectados.

Uma resposta completa nomeia a relação, substitui os valores dados e enuncia o resultado na linguagem do problema. Quando houver um segundo método disponível, compare os dois resultados antes de passar para a próxima questão.
