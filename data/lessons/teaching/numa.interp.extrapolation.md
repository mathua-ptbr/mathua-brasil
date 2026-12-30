# Extrapolação e Seus Perigos

**Extrapolação:** estimar uma função fora do intervalo dos dados, onde nada restringe o ajuste e o erro pode crescer rapidamente.

## Além dos dados

A interpolação é segura porque os dados cercam o ponto de consulta e mantêm a curva no lugar. A extrapolação não tem dados além do último nó, então o interpolante fica livre para se desviar. A fórmula do erro torna isso preciso: o produto das distâncias aos nós cresce sem limite fora do intervalo, e o termo da derivada também é ilimitado.

## Resolvido: a cota de erro crescente

Um polinômio que se ajusta bem aos dados dentro de seu intervalo pode se curvar acentuadamente logo além do último ponto. Prever o dobro da distância pode multiplicar a cota de erro muitas vezes, porque a cota é proporcional às distâncias a cada nó. Uma previsão um passo além dos dados é arriscada; uma previsão dez passos adiante geralmente é inútil.

## As exceções cuidadosas

A extrapolação de Richardson não é a mesma coisa: ela extrapola o limite de uma sequência numérica usando a forma conhecida do erro, não uma curva ajustada além de seus dados. Quando um modelo físico restringe o comportamento fora dos dados, uma extrapolação fundamentada pode funcionar. Na ausência de tal modelo, uma previsão muito além dos dados deve ser reportada com uma incerteza muito maior.
