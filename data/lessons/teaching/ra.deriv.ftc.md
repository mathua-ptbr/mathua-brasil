# O Teorema Fundamental do Cálculo

**Teorema fundamental do cálculo:** a diferenciação e a integração são processos inversos, de modo que uma integral com limite superior variável se diferencia de volta para o integrando, e uma integral definida é a variação de uma primitiva.

## Duas metades

O teorema tem duas metades que se encaram mutuamente. A primeira diz que, se uma função é contínua, então a integral de uma base fixa até um limite superior variável, como função do limite, tem derivada igual ao integrando nesse limite. A segunda diz que uma integral definida é igual à diferença de qualquer primitiva calculada nos extremos. Juntas, elas invertem a diferenciação e a integração, convertendo o difícil limite de somas na fácil busca por uma primitiva.

## Por que ele vale

A integral com limite variável varia aproximadamente pelo integrando no limite superior vezes o pequeno acréscimo do limite, porque em um intervalo minúsculo a função é quase constante. Dividir pelo acréscimo e fazê-lo tender a zero faz o quociente de diferenças tender ao integrando, o que é a primeira metade. A segunda metade decorre de escrever a integral com limite variável como uma primitiva e usar o teorema do valor médio para mostrar que toda primitiva difere dela por uma constante, de modo que a variação ao longo de um intervalo é a mesma para todas elas.

## Resolvido: uma integral definida

Para um integrando linear, a primitiva é uma função quadrática mais um termo linear, e calculá-la no extremo superior e subtrair seu valor no extremo inferior dá a integral. Calcular no extremo inferior elimina a constante de integração, de modo que apenas a variação da primitiva sobrevive. Esta é a prática rotineira da segunda metade: encontrar uma primitiva, calculá-la nos dois extremos e subtrair. O valor é exato, porque a primitiva já codifica o limite das somas.
