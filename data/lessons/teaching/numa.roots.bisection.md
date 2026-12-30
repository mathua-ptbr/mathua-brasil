# O Método da Bissecção

**Bissecção:** dividir repetidamente pela metade um intervalo que contém uma mudança de sinal da função, mantendo a metade cujos extremos ainda delimitam uma raiz.

## Dividindo um intervalo pela metade

Se uma função contínua tem sinais opostos em dois pontos, ela tem uma raiz entre eles. Calcular o ponto médio decide qual metade ainda delimita uma raiz, e o intervalo é substituído por essa metade. Cada passo reduz pela metade a incerteza na localização da raiz, de modo que a largura cai por um fator de dois a cada vez.

## Resolvido: contando os passos

Partindo de um intervalo de largura oito, cada bissecção reduz a largura pela metade. Para levar a largura até um meio, a razão é dezesseis, e o logaritmo na base dois de dezesseis é quatro, então quatro passos bastam. Em geral, o número de passos é o menor inteiro maior ou igual ao logaritmo na base dois da largura inicial dividida pela tolerância.

## Pontos fortes e limitações

A bissecção sempre converge quando o intervalo inicial é válido, e seu limitante de erro é conhecido de antemão. Ela usa apenas o sinal da função, portanto não precisa de derivada e não pode divergir. Seu preço é a velocidade: ela descarta o valor numérico das imagens da função, então converge linearmente e devagar em comparação com métodos que os utilizam.
