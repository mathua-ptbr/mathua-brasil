# O Processo de Gram-Schmidt

Gram-Schmidt transforma uma base em uma base ortogonal sem alterar o subespaço que ela gera. A projeção de cada novo vetor sobre as direções anteriores é removida, de modo que o que resta é perpendicular a todas elas.

## Ortogonalizando Dois Vetores

Comece com vetores independentes $v_1$ e $v_2$. Mantenha $u_1 = v_1$. A projeção de $v_2$ sobre $u_1$ é

$$\operatorname{proj}_{u_1}(v_2) = \frac{v_2 \cdot u_1}{u_1 \cdot u_1} u_1.$$

Subtraia-a para obter $u_2 = v_2 - \operatorname{proj}_{u_1}(v_2)$. Então $u_2 \cdot u_1 = 0$, e $u_1, u_2$ geram o mesmo plano que $v_1, v_2$.

## A Fórmula de Gram-Schmidt

Para uma lista $v_1, \ldots, v_k$, defina $u_1 = v_1$ e, para cada índice seguinte,

$$u_j = v_j - \sum_{i=1}^{j-1} \frac{v_j \cdot u_i}{u_i \cdot u_i} u_i.$$

Cada denominador é diferente de zero porque os vetores anteriores são independentes. A lista resultante é ortogonal e tem o mesmo gerador em cada etapa.

## De Bases Ortogonais para Bases Ortonormais

Divida cada $u_j$ pela sua norma para obter $q_j = u_j / \|u_j\|$. Os vetores $q_j$ têm comprimento unitário e são mutuamente perpendiculares, portanto formam uma base ortonormal. Reunindo-os como colunas, obtém-se uma matriz $Q$ com $Q^T Q = I$, que é o primeiro fator em uma decomposição QR.
