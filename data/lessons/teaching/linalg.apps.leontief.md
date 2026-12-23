# Modelos de Insumo-Produto de Leontief

Uma economia pode ser dividida em setores que consomem a produção uns dos outros. Um modelo de Leontief registra essas demandas internas e pergunta quanto cada setor deve produzir para atender a uma demanda final.

## Matrizes de Consumo e de Tecnologia

Seja \(A\) a matriz de tecnologia. Sua entrada \(a_{ij}\) é a quantidade da produção do setor \(i\) necessária para produzir uma unidade da produção do setor \(j\). Cada coluna, portanto, descreve os insumos consumidos por um setor.

Para uma economia de dois setores, a matriz tem quatro entradas: \(a_{11}\), \(a_{12}\), \(a_{21}\) e \(a_{22}\). A primeira coluna lista o que o setor 1 consome, e a segunda coluna lista o que o setor 2 consome.

As somas das linhas de \(A\) medem quanto da produção de um setor é consumido por todos os setores por unidade de produção total. Uma soma de linha menor que 1 deixa produção para a demanda final.

## Resolvendo (I - A)x = d

Seja \(x\) a produção total e \(d\) a demanda final. O consumo interno é \(Ax\), então a equação de equilíbrio é

\(x = Ax + d\).

Reorganizando, obtemos

\((I-A)x = d\).

Quando \(I-A\) é invertível, o plano de produção é

\(x = (I-A)^{-1}d\).

Para uma economia de um único setor com coeficiente de tecnologia \(a\), isso se reduz a \(x=d/(1-a)\). Um setor que consome metade de sua própria produção deve produzir o dobro da demanda final.

## Economias Produtivas e a Inversa

A matriz \(I-A\) é invertível quando seu determinante é diferente de zero. Para um modelo de dois setores,

\(\det(I-A)=(1-a_{11})(1-a_{22})-a_{12}a_{21}\).

Um determinante positivo com entradas não negativas indica que a economia pode atender à demanda final sem produção negativa. Tal economia é chamada de produtiva.

A inversa \((I-A)^{-1}\) é a matriz de requisitos totais. Suas entradas mostram quanto de produção extra cada setor deve gerar, direta e indiretamente, para uma unidade adicional de demanda final. Os modelos de Leontief, portanto, transformam um sistema de equações de equilíbrio em uma ferramenta prática de planejamento.
