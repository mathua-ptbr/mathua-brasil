# Gradientes por diferenças finitas

Uma diferença finita aproxima uma derivada a partir de valores da função em pontos próximos. O tamanho do passo equilibra o erro de truncamento contra o erro de arredondamento, e os dois erros puxam em direções opostas.

## O balanço de erros

Uma diferença avançada tem erro de truncamento proporcional ao passo e erro de arredondamento proporcional ao inverso do passo. A melhor escolha fica próxima da raiz quadrada da precisão de máquina.

## Diferenças centrais

Uma diferença central cancela o termo de primeira ordem e deixa um erro de truncamento quadrático. Ela custa duas avaliações e amplia a faixa de passos utilizável, e é por isso que é o padrão para uma única derivada.

## Gradientes em muitas dimensões

Um gradiente completo custa uma avaliação por coordenada com diferenças avançadas e duas com centrais. Esse custo é o que motiva a diferenciação automática e os métodos adjuntos.

Para verificar sua compreensão, nomeie o erro de truncamento, cancele o termo de primeira ordem e conte as avaliações por coordenada.

As diferenças finitas são o recurso de reserva quando não existe derivada analítica, e sua precisão é limitada pela raiz quadrada da precisão de máquina.
