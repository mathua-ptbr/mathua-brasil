# Contando funções sobrejetoras

## Escolhendo o conjunto imagem

Uma função de um conjunto de \(m\) elementos para um conjunto de \(n\) elementos é sobrejetora quando todo elemento do contradomínio é atingido pelo menos uma vez. Contá-las significa remover os casos que deixam de atingir alguma imagem.

A remoção é a parte difícil, porque os casos se sobrepõem. Para contar pelo conjunto imagem, em vez disso, fixe quais elementos são atingidos: se a imagem tem exatamente \(n\) elementos não há nada a escolher, mas uma sobrejeção é equivalentemente uma partição do domínio de \(m\) elementos em \(n\) blocos rotulados não vazios, sendo cada bloco a pré-imagem de um elemento do contradomínio. Dividir a contagem dessa forma dá

\[\operatorname{onto}(m,n) = n!\,S(m,n),\]

onde \(S(m,n)\) é o número de Stirling de segunda espécie, o número de maneiras de dividir \(m\) objetos rotulados em \(n\) blocos não rotulados não vazios. O \(n!\) recoloca os rótulos. Esta é a versão a usar quando os blocos são o que você está contando; a fórmula de inclusão-exclusão abaixo é a versão a usar quando você quer apenas o número.

## Inclusão e exclusão

Comece com todas as \(n^m\) funções e subtraia aquelas que deixam de atingir pelo menos uma imagem. Deixar de atingir uma imagem específica deixa \((n-1)^m\) funções, há \(n\) imagens para deixar de atingir, e somar de volta as que deixam de atingir duas mantém a contabilidade correta:

\[\sum_{i=0}^{n} (-1)^i \binom{n}{i} (n-i)^m.\]

Para \(m = 4\) e \(n = 2\) o valor é \(2^4 - 2 \cdot 1^4 = 14\). A soma alterna porque uma função que deixa de atingir \(k\) imagens foi subtraída \(k\) vezes e somada de volta \(\binom{k}{2}\) vezes.

A soma alternada é o princípio da inclusão-exclusão aplicado aos eventos \(A_j\) = "a imagem \(j\) não é atingida". Uma função que deixa de atingir exatamente \(k\) imagens está em \(\binom{k}{i}\) das interseções de \(i\) conjuntos, então sua contribuição total é \(\sum_i (-1)^i\binom{k}{i}\), que é 0 a menos que \(k=0\), e 1 quando \(k=0\). Toda não sobrejeção se cancela e toda sobrejeção conta uma vez.

Vale calcular mais dois valores para ver a fórmula funcionar. Para \(m=5\), \(n=3\):

\[3^5 - 3\cdot2^5 + 3\cdot1^5 = 243 - 96 + 3 = 150,\]

e a contabilidade confere: \(S(5,3)=25\), então \(3!\cdot25=150\). Para \(m=4\), \(n=4\) a soma é \(4^4 - 4\cdot3^4 + 6\cdot2^4 - 4\cdot1^4 = 256 - 324 + 96 - 4 = 24\), que é \(4!\), como deve ser.

## O caso que importa

A contagem é zero quando \(n > m\), o que a fórmula produz por si só em vez de precisar de uma regra separada, e é \(n!\) quando \(m = n\), já que uma função sobrejetora entre conjuntos finitos de mesma cardinalidade é uma bijeção.

Os dois extremos têm uma explicação comum. Uma sobrejeção precisa de pelo menos um elemento do domínio por imagem, então \(n>m\) é impossível e a soma alternada se cancela para 0; e quando \(m=n\) os blocos são todos unitários, então a única liberdade é qual elemento do domínio vai para qual imagem, o que dá \(n!\).

Vale conhecer o primeiro caso além da diagonal, porque é onde a fórmula deixa de ser um cancelamento alternado e passa a ser combinatória. Com \(m=n+1\), exatamente uma imagem é atingida duas vezes e as demais uma vez, então

\[\operatorname{onto}(n+1,n) = n!\binom{n+1}{2},\]

escolhendo o par que compartilha uma imagem e depois rotulando as \(n\) imagens. Para \(n=3\) isso dá \(6\cdot6=36\). A soma alternada dá o mesmo número para \(m=4\), \(n=3\):

\[3^4 - 3\cdot2^4 + 3\cdot1^4 = 81 - 48 + 3 = 36.\]

Os dois caminhos são a mesma contagem, que é o ponto de manter ambos: a forma de Stirling diz o que uma sobrejeção *é*, e a soma alternada calcula quantas existem.

Um erro comum é contar as funções sobrejetoras como \(n!\cdot S(m,n)\) com os blocos preenchidos na ordem errada, ou usar \(n^m - n(n-1)^m\) e parar por aí. O segundo subconta exatamente quando \(m\) é grande o suficiente para uma função deixar de atingir duas imagens, o que o valor \(m=5, n=3\) mostra: a expressão truncada dá \(243-96=147\), e 150 é o correto.
