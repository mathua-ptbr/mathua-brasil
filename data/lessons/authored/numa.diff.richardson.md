# Extrapolação de Richardson

A extrapolação de Richardson combina duas aproximações com tamanhos de passo diferentes para cancelar o termo de erro dominante.

## A expansão do erro

Se uma aproximação tem erro \(O(h^2)\), reduzir o passo pela metade reduz o erro por um fator de quatro. Os erros dominantes em \(h\) e \(h/2\) são proporcionais.

As duas aproximações compartilham o mesmo limite, então uma diferença ponderada pode cancelar o termo \(h^2\).

O cancelamento funciona termo a termo na expansão do erro.

## A fórmula de extrapolação

Para erro de segunda ordem, o valor extrapolado é \((4D(h/2)-D(h))/3\). Os pesos 4/3 e -1/3 cancelam o termo dominante.

O resultado tem precisão de quarta ordem quando o método original é de segunda ordem e a expansão do erro é suave.

A fórmula usa a razão dos fatores de erro, não os valores em si.

## Ordem superior e cuidados

Para um erro de ordem \(h^p\), o fator de correção é \(2^p\). A extrapolação de ordem superior precisa de mais aproximações.

A extrapolação pressupõe uma expansão regular do erro. Perto de uma singularidade ou com dados ruidosos, ela pode piorar a estimativa.

Dois níveis de extrapolação são comuns, mas cada nível adicional precisa de outro tamanho de passo.
