# Região de capacidade do canal de múltiplo acesso

Em um canal de múltiplo acesso, dois ou mais transmissores transmitem simultaneamente para um único receptor. Seus sinais interferem entre si, de modo que os pares de taxas alcançáveis satisfazem limites individuais juntamente com um limite de taxa-soma, em vez de formarem um simples retângulo.

## Modelo do canal gaussiano de múltiplo acesso

Um canal gaussiano de múltiplo acesso com dois usuários, em tempo discreto real, tem saída $Y=X_1+X_2+Z$, onde $Z\sim N(0,N)$ e o usuário $i$ tem restrição de potência média $P_i$. Cada usuário escolhe uma mensagem e um livro-código independentes. O receptor observa a superposição mais o ruído e decodifica conjuntamente ambas as mensagens. A região de capacidade, em bits por uso real do canal, é o conjunto de pares não negativos $(R_1,R_2)$ que satisfazem
$$R_1\le \tfrac12\log_2\left(1+\frac{P_1}{N}\right),\qquad R_2\le\tfrac12\log_2\left(1+\frac{P_2}{N}\right),$$
$$R_1+R_2\le \tfrac12\log_2\left(1+\frac{P_1+P_2}{N}\right).$$
A região é um pentágono determinado por essas três desigualdades e é convexa.

## Região de capacidade e pontos de canto

A capacidade de soma é atingida na fronteira inclinada de taxa-soma:
$$C_{\mathrm{sum}}=\tfrac12\log_2\left(1+\frac{P_1+P_2}{N}\right).$$
Um ponto de canto dessa fronteira é
$$R_1=\tfrac12\log_2\left(1+\frac{P_1}{N+P_2}\right),\qquad R_2=\tfrac12\log_2\left(1+\frac{P_2}{N}\right),$$
e o outro é obtido trocando os usuários. No primeiro canto, o usuário 2 é decodificado enquanto o usuário 1 é tratado como ruído, e então o usuário 1 é decodificado após o usuário 2 ser subtraído. Todo ponto da fronteira é uma combinação convexa desses dois pontos de canto, pois a restrição de taxa-soma é linear.

## Alcançabilidade: cancelamento sucessivo e compartilhamento de tempo

A alcançabilidade usa a superposição de livros-código gaussianos independentes. Se o usuário 1 for decodificado por último, o receptor primeiro decodifica o usuário 2 tratando o usuário 1 como ruído gaussiano, atingindo $R_2\le\tfrac12\log_2(1+P_2/(N+P_1))$, depois subtrai o sinal decodificado do usuário 2 e decodifica o usuário 1 à taxa $\tfrac12\log_2(1+P_1/N)$. O compartilhamento de tempo entre os dois pontos de canto preenche o segmento reto de taxa-soma e cobre todo o pentágono. A recíproca usa as desigualdades de polimatroide provenientes da desigualdade de Fano e a desigualdade da potência da entropia para somas gaussianas de potências independentes.

## Dedução

Para $Y=X_1+X_2+Z$ com $Z\sim N(0,N)$ e restrições de potência $P_1,P_2$, os limites de polimatroide provenientes da desigualdade de Fano e da desigualdade da potência da entropia são
$$R_1\le\tfrac12\log_2(1+P_1/N),\quad R_2\le\tfrac12\log_2(1+P_2/N),\quad R_1+R_2\le\tfrac12\log_2(1+(P_1+P_2)/N).$$
O cancelamento sucessivo atinge o canto em que o usuário 2 é decodificado tratando o usuário 1 como ruído e o usuário 1 é decodificado após a subtração; o compartilhamento de tempo entre os dois cantos preenche a aresta de taxa-soma.

## Exemplo resolvido

Considere dois usuários com potências $P_1=4$, $P_2=1$ e variância de ruído $N=1$. A capacidade de soma é
$$C_{\mathrm{sum}}=\tfrac12\log_2(1+5)=\tfrac12\log_2 6=1,292481\text{ bits por uso}.$$
Os limites individuais são $R_1\le\tfrac12\log_2 5=1,160964$ e $R_2\le\tfrac12\log_2 2=0,5$. No canto em que o usuário 2 é decodificado por último, $R_1=\tfrac12\log_2(1+4/(1+1))=\tfrac12\log_2 3=0,792481$ e $R_2=0,5$, cuja soma é 1,292481. Trocando os papéis, obtém-se $R_1=1,160964$ e $R_2=\tfrac12\log_2(1+1/5)=0,131517$, somando novamente 1,292481.

## Contraexemplo

Somar as capacidades de usuário único superestima a taxa-soma alcançável. Os máximos individuais no exemplo são 1,160964 e 0,5 bits por uso, com soma 1,660964 bits. O limite de taxa-soma é de apenas 1,292481 bits por uso, de modo que transmitir simultaneamente ambos os usuários às suas taxas de usuário único é impossível, pois o sinal de cada usuário atua como interferência para o outro. Tratar o MAC como dois canais ponto a ponto independentes viola a desigualdade de taxa-soma.

### Erro comum

Um erro comum é supor que cada usuário pode atingir independentemente sua capacidade de usuário único, independentemente da potência do outro usuário, ou usar o compartilhamento de tempo como a única forma de compartilhar o canal. O cancelamento sucessivo de interferência com superposição atinge todo o pentágono sem precisar de separação ortogonal em tempo ou frequência. Outro erro é confundir qual usuário é decodificado primeiro em um dado ponto de canto.

## Conceitos relacionados

Esta aula baseia-se na capacidade do canal gaussiano e na desigualdade de Fano e conecta-se à codificação distribuída de fontes de Slepian-Wolf e aos canais de radiodifusão.
