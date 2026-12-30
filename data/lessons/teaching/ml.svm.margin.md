# Máquinas de vetores de suporte e margens

## A ideia da margem máxima

Uma máquina de vetores de suporte separa duas classes com um hiperplano e escolhe o hiperplano cuja margem seja a mais larga possível. A margem é a distância entre os dois hiperplanos de suporte paralelos, cada um tocando o ponto mais próximo de cada classe.

Para um vetor de pesos w e um viés b, a fronteira de decisão é o conjunto de pontos com w escalar x + b = 0. Escalar w e b não altera essa fronteira, então a escala é fixada exigindo que os pontos de treino mais próximos satisfaçam |w escalar x + b| = 1.

## Cálculo da margem

A distância de um ponto à fronteira é |w escalar x + b| dividida pela norma de w. Com os pontos mais próximos à distância um na expressão escalada, a largura total da margem torna-se 2 dividido pela norma de w.

Maximizar a margem é, portanto, o mesmo que minimizar a norma de w ao quadrado sujeita à restrição de que todo ponto de treino esteja do lado correto e fora da margem.

## Vetores de suporte e folga

Apenas os pontos que estão exatamente sobre a margem, ou que a violam na versão de margem suave, influenciam a solução. Esses são os vetores de suporte, e remover qualquer outro ponto de treino deixa a fronteira ajustada inalterada.

O parâmetro de margem suave C controla o compromisso entre uma margem larga e a penalidade paga por pontos que caem dentro da margem ou do lado errado. Um C pequeno tolera mais violações, enquanto um C muito grande se aproxima da solução de margem rígida.
