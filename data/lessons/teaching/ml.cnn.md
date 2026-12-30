# Redes Neurais Convolucionais

**CNN:** Camadas que deslizam pequenos filtros treináveis sobre a entrada, reutilizando os mesmos pesos em cada posição para detectar padrões locais, seguidas por ativações ReLU e pooling. O compartilhamento de pesos as torna o padrão para dados de imagem.

## Resolvido: tamanho da saída

Considere uma imagem $5\times 5$, um filtro $3\times 3$, passo 1, sem preenchimento:
1. Deslize o filtro: ele cabe nas linhas 1–3, 2–4, 3–5, ou seja, 3 posições na vertical e 3 na horizontal.
2. Em geral, $(5-3)/1 + 1 = 3$ posições por lado, então a saída é $3\times 3$.
3. Cada célula da saída corresponde a um posicionamento do filtro: 9 multiplicações e somas, 9 posicionamentos, 81 operações no total.

Assim, a aritmética da convolução é uma contagem de posicionamentos: o tamanho da saída decorre do tamanho da entrada, do tamanho do filtro, do passo e do preenchimento.

## Resolvido: por que o compartilhamento economiza parâmetros

Considere a mesma entrada $5\times 5$ mapeada para 9 saídas:
1. Uma camada totalmente conectada precisa de $25\cdot 9 = 225$ pesos mais 9 vieses, e cada par entrada-saída é independente.
2. Um filtro convolucional $3\times 3$ precisa de 9 pesos mais 1 viés, reutilizados nas 9 posições.
3. Menos parâmetros significa menos memorização e mais robustez à translação: o mesmo detector de bordas é acionado onde quer que a borda apareça.

Assim, o compartilhamento troca a liberdade específica de posição pela eficiência amostral, a troca certa sempre que a localização não deve importar.

## Quando as convoluções estão erradas

Em dados sem localidade espacial (pixels embaralhados, atributos tabulares), a hipótese de localidade não traz benefício algum e a restrição apenas prejudica. Use convolução onde os vizinhos se correlacionam; use camadas totalmente conectadas ou de atenção onde isso não ocorre.
