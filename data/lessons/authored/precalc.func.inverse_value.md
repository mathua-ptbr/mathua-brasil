# Funções inversas

## Desfazendo a função

A inversa de \(f\), escrita \(f^{-1}\), desfaz o que ela faz: \(f^{-1}(f(x)) = x\) e \(f(f^{-1}(y)) = y\). Apenas funções injetoras têm inversa, porque uma inversa precisa enviar cada valor de saída de volta a uma única entrada.

Para \(f(x) = 3x + 2\), resolver \(3x + 2 = y\) dá \(f^{-1}(y) = (y-2)/3\), e \(f^{-1}(11) = 3\).

A condição de injetividade é o requisito inteiro, e um contraexemplo a torna concreta. A função \(x^2\) em todo o \(\mathbb{R}\) envia tanto 3 quanto \(-3\) para 9, então uma inversa teria que enviar 9 para dois números diferentes ao mesmo tempo, o que nenhuma função faz. Restringir o domínio a \(x\ge0\) elimina a ambiguidade e dá a inversa \(\sqrt{y}\), definida para \(y\ge0\).

O procedimento para encontrar uma inversa é sempre o mesmo: escreva \(y=f(x)\), resolva para \(x\) em termos de \(y\) e depois troque os nomes. Um exemplo racional mostra por que a troca é uma questão de notação, e não de álgebra: com

\[f(x) = \frac{2x+1}{x-3},\]

a equação \(y(x-3)=2x+1\) se rearranja para \(x(y-2)=3y+1\), então \(x=(3y+1)/(y-2)\) e

\[f^{-1}(y) = \frac{3y+1}{y-2}, \qquad y\neq2.\]

A verificação é a definição, não um rearranjo: \(f(1)=(3)/(-2)=-3/2\) e \(f^{-1}(-3/2)=(-9/2+1)/(-3/2-2)=(-7/2)/(-7/2)=1\). As duas composições retornam a entrada, que é o que as duas equações da definição exigem.

## Desfazendo na ordem inversa

A inversa de uma cadeia de operações as desfaz na ordem oposta: se \(f\) multiplica por 3 e depois soma 2, sua inversa subtrai 2 e depois divide por 3. Essa reversão é o motivo pelo qual a inversa não é simplesmente a expressão lida da esquerda para a direita, mas sim as operações realizadas de trás para frente.

A regra por trás disso é uma identidade de composição. Se \(f=g\circ h\), ou seja, \(f(x)=g(h(x))\), então desfazer primeiro a função externa dá \(f^{-1}=h^{-1}\circ g^{-1}\): aplique \(g^{-1}\), depois \(h^{-1}\). Colocar as meias e depois os sapatos é a ilustração usual, e sua inversa é tirar os sapatos antes de tirar as meias.

Uma cadeia com uma raiz mostra a mesma reversão com uma restrição de domínio associada. Tome

\[f(x) = \sqrt{2x+5},\]

que é definida para \(x\ge-5/2\) e assume valores \(y\ge0\). Elevar ao quadrado primeiro e depois desfazer a operação interna dá \(y^2=2x+5\), então

\[f^{-1}(y) = \frac{y^2-5}{2}, \qquad y\ge0.\]

A restrição \(y\ge0\) não é enfeite. Sem ela, a expressão \((y^2-5)/2\) aceitaria \(y=-3\) e retornaria 2, mas \(f(2)=\sqrt{9}=3\), e não \(-3\), porque a raiz quadrada é definida como a não negativa. A inversa de uma função é uma função apenas na imagem da original, e é daí que vem a restrição.

## Gráficos e domínios

O gráfico de \(f^{-1}\) é o gráfico de \(f\) refletido na reta \(y = x\), porque trocar os papéis de entrada e saída troca os eixos. Uma restrição no domínio de \(f\) se torna uma restrição na imagem de \(f^{-1}\), e essa restrição costuma ser justamente o que torna a função injetora em primeiro lugar.

A reflexão é exata, e não aproximada: o ponto \((a,b)\) está no gráfico de \(f\) precisamente quando \((b,a)\) está no gráfico de \(f^{-1}\), e \((b,a)\) é a imagem espelhada de \((a,b)\) em relação a \(y=x\). Isso dá sentido ao teste da reta horizontal. Uma reta horizontal \(y=b\) encontra o gráfico de \(f\) uma única vez exatamente quando \(b\) está na imagem e a pré-imagem é única, o que é a mesma afirmação que o teste da reta vertical aplicado ao gráfico refletido.

Domínio e imagem trocam de lugar no par, então vale enunciar a troca separadamente:

\[\operatorname{dom}(f^{-1}) = \operatorname{range}(f), \qquad \operatorname{range}(f^{-1}) = \operatorname{dom}(f).\]

Para \(f(x)=x^2\) com domínio \([0,\infty)\), a imagem é \([0,\infty)\) e \(f^{-1}(y)=\sqrt{y}\) tem o mesmo intervalo como domínio; a simetria é uma coincidência deste exemplo, não uma regra. Para \(f(x)=e^{x}\), o domínio é \(\mathbb{R}\) e a imagem é \((0,\infty)\), então a inversa \(\ln y\) tem domínio \((0,\infty)\) e imagem \(\mathbb{R}\).

Vale guardar uma condição suficiente: uma função estritamente crescente é injetora, então tem inversa em sua imagem, e o mesmo vale para estritamente decrescente. Isso cobre todos os exemplos acima sem precisar traçar uma reta. Não cobre toda função invertível: \(f(x)=1/x\) é decrescente em cada lado do zero separadamente, então o teste da reta horizontal continua sendo a afirmação geral.
