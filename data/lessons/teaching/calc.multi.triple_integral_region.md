# Integrais Triplas sobre Regiões Gerais

## Descrevendo uma Região Geral

Uma região tridimensional geral costuma ser descrita por inequações, e não por uma única caixa. Um exemplo comum é o tetraedro recortado do primeiro octante por um plano como \(x/a+y/b+z/c=1\). A integral externa percorre o intervalo de uma variável, e os limites internos são funções das variáveis que restam. Escrever a região como um conjunto de inequações é o passo que transforma uma figura em uma integral iterada.

A ordem de integração é uma escolha. Uma região que é incômoda na ordem \(dz\,dy\,dx\) pode se tornar simples após a projeção sobre um plano coordenado diferente. Esboce a projeção, identifique a fronteira curva e deixe a variável interna percorrer o intervalo entre as superfícies inferior e superior acima dessa projeção.

## Montando a Integral

Para uma região entre uma superfície inferior \(z=g(x,y)\) e uma superfície superior \(z=h(x,y)\), a integral interna percorre o intervalo de \(g(x,y)\) a \(h(x,y)\). A integral dupla restante percorre a projeção da região no plano \(xy\). Quando a região é um tetraedro, a projeção é um triângulo e a superfície superior é o plano que recorta o tetraedro a partir da caixa.

Um volume é a integral tripla da função constante um. Uma massa é a integral tripla da densidade, e um valor médio é a integral da função dividida pelo volume. Manter o significado em vista evita o erro comum de integrar a quantidade errada depois que os limites já foram estabelecidos.

## Calculando e Verificando

Calcule primeiro a integral interna, tratando as outras variáveis como constantes. O resultado é uma integral dupla, que é então calculada pelo mesmo procedimento de antes. Verifique a resposta comparando-a com um volume mais simples ou invertendo a ordem de integração quando ambas as ordens são possíveis. Um volume negativo, ou um volume maior que o de uma caixa que envolve a região, é um sinal de que algum limite foi invertido.

Para um tetraedro com interceptos \(a\), \(b\) e \(c\), o volume é \(abc/6\). Essa fórmula é útil como verificação mesmo quando o exercício pede um integrando diferente. Se o integrando é uma densidade constante, a massa é a densidade vezes o volume, então os dois cálculos devem coincidir.
