# A atingibilidade da codificação de canal com ruído de Shannon

O teorema da codificação de canal com ruído de Shannon mostra que toda taxa abaixo da capacidade é atingível com probabilidade de erro de bloco tendendo a zero. A prova usa livros-código aleatórios e decodificação conjuntamente típica, transformando o lema de empacotamento em uma afirmação explícita de existência.

## Atingibilidade e codificação aleatória

Para um canal discreto sem memória com capacidade $C$, toda taxa $R<C$ é atingível: para qualquer $\epsilon>0$ existe uma sequência de códigos de bloco com $2^{nR}$ mensagens e probabilidade de erro média tendendo a zero quando $n\to\infty$. A prova por codificação aleatória não constrói diretamente um código determinístico. Em vez disso, ela sorteia $M=2^{nR}$ palavras-código independentemente de uma distribuição de entrada que atinge a capacidade, mostra que a probabilidade de erro média sobre os livros-código aleatórios tende a zero e deduz que ao menos um livro-código determinístico também tem erro pequeno.

## Taxa, comprimento de bloco e número de mensagens

Um código de bloco de comprimento de bloco $n$ e $M$ mensagens tem taxa
$$R=\frac{\log_2 M}{n}\text{ bits por uso do canal}.$$
Para uma taxa alvo $R$ e expoente de mensagem $k=\log_2 M$, o comprimento de bloco mínimo em usos inteiros é $n=\lceil k/R\rceil$. Reciprocamente, um bloco de comprimento $n$ à taxa $R$ pode carregar cerca de $2^{nR}$ mensagens. O teorema da capacidade diz respeito a taxas em bits por uso do canal, então contagens de mensagens e comprimentos de bloco devem ser convertidos por meio dessa fórmula antes de comparar um código com $C$.

## Decodificação conjuntamente típica e a cota de união

O decodificador observa $y^n$ e procura uma mensagem $m$ tal que $(x^n(m),y^n)$ seja conjuntamente típico. Pela AEP conjunta, a mensagem correta passa no teste com probabilidade tendendo a um. Uma mensagem incorreta passa com probabilidade no máximo $2^{-n(I(X;Y)-\epsilon)}$ para $n$ grande. Uma cota de união sobre as $M-1$ mensagens erradas fornece um limitante superior para o erro que tende a zero quando $M\le 2^{n(I(X;Y)-2\epsilon)}$. Escolher a lei de entrada próxima da capacidade prova que todas as taxas abaixo de $C$ são atingíveis.

## Dedução

Sorteie $M=2^{nR}$ palavras-código independentemente de $p_X$. Para a mensagem correta, a tipicidade conjunta falha com probabilidade tendendo a zero. Para cada uma das $M-1$ mensagens erradas, a probabilidade de tipicidade conjunta com a saída recebida é no máximo $2^{-n(I(X;Y)-\epsilon)}$ para $n$ grande. A cota de união fornece
$$P_e\le (M-1)2^{-n(I(X;Y)-\epsilon)}+o(1),$$
que tende a zero quando $R<I(X;Y)$. Maximizar sobre as leis de entrada recupera toda taxa $R<C$.

## Exemplo resolvido

Suponha que um código carregue $M=16$ mensagens em blocos de $n=8$ usos do canal. Sua taxa é
$$R=\frac{\log_2 M}{n}=\frac{4}{8}=0,5\text{ bits por uso do canal}.$$
Se o canal é um BSC com probabilidade de cruzamento $\epsilon=1/4$, a capacidade é $C=1-h_2(1/4)=0,188722$ bits por uso, então $R=0,5>C$ está acima da capacidade e não existe código com erro tendendo a zero nessa taxa. Para um canal binário sem ruído a capacidade é 1 bit por uso, então $R=0,5<C$ é atingível. Para enviar $k=6$ bits à taxa $R=1,5$ bits por uso, o comprimento de bloco mínimo é $n=\lceil 6/1,5\rceil=4$ usos.

## Contraexemplo

Um livro-código aleatório não funciona em taxas acima da capacidade. Se sortearmos $M=2^{nR}$ palavras-código com $R>C$ e usarmos decodificação conjuntamente típica, a cota de união $M\,2^{-n(I-\epsilon)}$ cresce exponencialmente em vez de diminuir, e a probabilidade de erro verdadeira tende a um para canais sem memória. A aleatoriedade do livro-código não pode superar a cota da recíproca que limita todo código nessa taxa.

### Erro comum

Um erro comum é reportar a taxa como $\log_2 M$ sem dividir pelo comprimento de bloco $n$, ou exigir erro zero em $n$ finito a partir do teorema de atingibilidade. A atingibilidade fornece probabilidade de erro abaixo de qualquer limiar positivo prescrito para $n$ suficientemente grande, enquanto códigos com erro zero são uma subclasse restritiva separada. Outro erro é confundir o expoente da contagem de mensagens $nR$ com o número de usos $n$.

## Conceitos relacionados

Esta aula se baseia na tipicidade conjunta e leva à recíproca de Fano, aos expoentes de erro e à separação fonte-canal.
