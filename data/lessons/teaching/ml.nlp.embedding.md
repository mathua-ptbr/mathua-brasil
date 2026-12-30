# Word embeddings

## Representações distribuídas

Um word embedding mapeia cada token para um vetor denso, de modo que palavras semelhantes tenham vetores próximos. Os vetores são aprendidos a partir de estatísticas de coocorrência ou como parte do treinamento de um modelo de linguagem maior.

Um vocabulário de V tokens com dimensão de embedding d requer uma tabela de V vezes d números. A tabela geralmente é muito menor do que uma representação one-hot do mesmo vocabulário.

## Janelas de contexto

O treinamento skip-gram prevê palavras de contexto a partir de uma palavra central. Com tamanho de janela w, cada token é pareado com até w tokens de cada lado, de modo que uma sequência de n tokens gera cerca de 2 vezes w vezes n pares de treinamento antes dos efeitos de borda.

A amostragem negativa substitui o softmax completo sobre o vocabulário por um pequeno conjunto de pares positivos e negativos, o que torna o treinamento viável para vocabulários grandes.

## Usando embeddings

A similaridade de cosseno compara as direções de dois vetores e ignora seus comprimentos. Ela é calculada como o produto escalar dividido pelo produto das normas.

Quando dois espaços de embedding pré-treinados são concatenados, a dimensão resultante é a soma das duas dimensões. As camadas seguintes devem ser dimensionadas para essa largura combinada.
