# Conversa fiada e partições de Crawford-Sobel

Conversa fiada é a comunicação que não carrega custo direto nem compromisso vinculante, de modo que as mensagens só são críveis se o emissor informado tiver incentivos para revelar informações com veracidade. Nos modelos de Crawford-Sobel com espaço de estados contínuo e perda quadrática, as mensagens de equilíbrio particionam o espaço de estados em intervalos. A conversa fiada ainda pode transmitir informação parcial quando os interesses do emissor e do receptor não estão demasiadamente desalinhados.

## Partições de Crawford-Sobel e pontos de corte

Uma estratégia determinística de conversa fiada particiona o espaço de estados ordenado em intervalos, um por mensagem. Com $m$ estados e $k$ intervalos contíguos não vazios, uma partição é determinada pela escolha de $k-1$ pontos de corte entre os $m-1$ espaços entre estados adjacentes, o que dá
$$\binom{m-1}{k-1}$$
partições. Por exemplo, com $m=6$ estados e $k=3$ intervalos, a contagem é $\binom{5}{2}=10$. Cada intervalo é uma célula de mensagem e a ação do receptor é constante nessa célula.

## Equilíbrios de balbucio e não informativos

Em um equilíbrio de balbucio, o receptor ignora a mensagem e escolhe uma única ação ótima baseada apenas na distribuição a priori. Se essa ação fixa paga $a$ no estado 1 e $b$ no estado 2, e o estado 1 ocorre com probabilidade $p$ por cento, o pagamento esperado do receptor é
$$\frac{p}{100}a+\left(1-\frac{p}{100}\right)b.$$
Por exemplo, com $p=30$, $a=200$ e $b=50$, o pagamento é $0{,}3(200)+0{,}7(50)=95$. O balbucio sempre existe porque, se o receptor ignora as mensagens, o emissor fica indiferente e qualquer regra de mensagem é uma melhor resposta.

## Valor da informação em relação ao balbucio

Com dois estados igualmente prováveis, a informação completa permite ao receptor selecionar a ação ótima em cada estado, resultando em pagamento médio $(u_1+u_2)/2$, em que $u_1$ e $u_2$ são os pagamentos de informação completa condicionados ao estado. Se o balbucio rende $b$, o valor da informação completa é
$$\frac{u_1+u_2}{2}-b.$$
Por exemplo, com $u_1=300$, $u_2=100$ e $b=120$, o valor é $200-120=80$. Essa diferença é um limite superior para o que qualquer equilíbrio de conversa fiada pode alcançar em relação ao balbucio.

## Definição

Um jogo de conversa fiada consiste em um emissor que observa um estado $\theta\in\Theta$ sorteado de uma distribuição a priori e envia uma mensagem $m\in M$ sem custo, e um receptor que observa $m$ e escolhe uma ação $a\in A$. Os pagamentos são $u_S(\theta,a)$ e $u_R(\theta,a)$. Um equilíbrio de balbucio é aquele em que a ação do receptor é constante em $m$; um equilíbrio informativo particiona $\Theta$ em células de mensagem nas quais o emissor relata de forma diferente. No modelo de Crawford-Sobel com perda quadrática, a ação ideal do emissor é $\theta+b$ e a ação ideal do receptor é $\theta$.

## Dedução

Se uma mensagem é enviada em um intervalo $I$ de estados, o receptor atualiza pela regra de Bayes para a distribuição condicional de $\theta$ dado $\theta\in I$ e escolhe a ação que maximiza o pagamento esperado. No modelo de Crawford-Sobel com perda quadrática, a ação ótima do receptor é a média condicional de $\theta$ em $I$, enquanto o emissor prefere a média condicional mais o viés $b$. Para que uma mensagem seja enviada em $I$, o emissor deve preferir a ação induzida por essa mensagem à ação induzida por qualquer outra mensagem para todo estado em $I$. Com $k$ intervalos em um espaço de estados uniforme, as indiferenças nas fronteiras determinam $k-1$ pontos de corte, e o número de partições combinatórias de $m$ estados discretos em $k$ intervalos é $\binom{m-1}{k-1}$.

## Exemplo resolvido

Um emissor relata uma entre duas mensagens sobre um estado uniformemente distribuído em $\{1,2,3,4,5,6\}$. Uma partição em intervalos baixo e alto poderia ser $\{1,2,3\}$ e $\{4,5,6\}$. Se o receptor usa a média do intervalo, as ações implicadas são 2 e 5. Para que a partição seja um equilíbrio, o emissor deve preferir a ação 2 à 5 nos estados 1, 2, 3 e preferir 5 a 2 nos estados 4, 5, 6, o que depende do viés do emissor. Sem viés, o emissor prefere a ação mais próxima do estado verdadeiro, então no estado 3 a ação 2 está mais próxima do que 5 e no estado 4 a ação 5 está mais próxima do que 2; o corte entre 3 e 4 é consistente.

## Contraexemplo

A conversa fiada pode ser totalmente não informativa mesmo quando a comunicação é gratuita. Se o viés do emissor for maior que metade da distância entre as ações preferidas do receptor em células de partição adjacentes, o emissor sempre quer exagerar o estado e nenhuma partição não degenerada satisfaz a compatibilidade de incentivos do emissor. Então existem apenas equilíbrios de balbucio. Além disso, uma única mensagem usada em todos os estados é balbucio, independentemente das preferências do emissor.

### Erro comum

Os estudantes às vezes supõem que a comunicação gratuita é automaticamente verídica ou que mais mensagens sempre melhoram a informação. A conversa fiada é limitada por interesses conflitantes, e mensagens usadas em estados sobrepostos devem ser compatíveis com os incentivos do emissor, de modo que os pontos de corte da partição não podem ser colocados arbitrariamente.

## Conceitos relacionados

Esta aula se baseia no equilíbrio bayesiano perfeito e na atualização de crenças.
