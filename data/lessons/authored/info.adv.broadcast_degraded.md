# Canais de transmissão degradados e codificação por superposição

Um canal de transmissão envia um sinal de um único transmissor para vários receptores com diferentes qualidades de canal. Em um canal de transmissão degradado, a observação de um receptor é uma versão degradada da observação do outro, e a codificação por superposição atinge o compromisso de capacidade entre os usuários.

## Canal de transmissão e ordem degradada

Em um canal de transmissão com dois receptores, o transmissor envia uma entrada comum $X$ e os receptores observam $Y_1$ e $Y_2$ por meio de leis condicionais $p(y_1,y_2\mid x)$. O canal é degradado quando existe uma ordenação, digamos que o receptor 1 é mais forte, tal que $X-Y_1-Y_2$ forma uma cadeia de Markov. Equivalentemente, o receptor 1 pode simular a observação do receptor 2 por meio de processamento adicional sem ruído. Em um canal de transmissão gaussiano degradado, os receptores veem $Y_1=X+Z_1$ e $Y_2=X+Z_2$ com ruídos gaussianos independentes satisfazendo $N_1<N_2$, de modo que o receptor 1 tem o canal mais limpo e o receptor 2 é o usuário mais fraco.

## Codificação por superposição para canais degradados

Na codificação por superposição, o codificador divide sua potência em um fluxo privado $X_1$ para o receptor forte e um fluxo comum $X_2$ para o receptor fraco: $X=X_1+X_2$ com potências $\alpha P$ e $(1-\alpha)P$ para uma fração de potência $\alpha\in[0,1]$. O receptor fraco decodifica $X_2$ tratando $X_1$ como ruído, atingindo a taxa
$$R_2=\tfrac12\log_2\left(1+\frac{(1-\alpha)P}{N_2+\alpha P}\right).$$
O receptor forte não pode se beneficiar indefinidamente tratando $X_1$ como ruído: ele primeiro decodifica $X_2$ usando seu canal mais limpo, o que fornece uma taxa comum maior $\tfrac12\log_2(1+(1-\alpha)P/(N_1+\alpha P))\ge R_2$, depois subtrai $X_2$ e decodifica seu fluxo privado à taxa
$$R_1=\tfrac12\log_2\left(1+\frac{\alpha P}{N_1}\right).$$

## Região de capacidade e compromissos de taxa

Para o canal de transmissão gaussiano degradado, a região de capacidade é a união sobre $\alpha\in[0,1]$ dos pares de taxas $(R_1,R_2)$ dados por essas fórmulas, equivalentemente a envoltória convexa da curva de compromisso. A codificação por superposição atinge a fronteira, e a recíproca usa a condição de Markov degradada juntamente com uma variável aleatória auxiliar representando o centro da nuvem. O compartilhamento de tempo entre pontos de usuário único fica estritamente dentro da região em taxas intermediárias, enquanto a codificação por superposição produz pontos acima da linha de compartilhamento de tempo. Quando $\alpha=0$, toda a potência vai para o fluxo comum e a taxa do usuário forte é zero. Quando $\alpha=1$, toda a potência vai para o fluxo privado forte e o usuário fraco obtém taxa zero.

## Dedução

Em um canal de transmissão gaussiano degradado $X-Y_1-Y_2$ com variâncias de ruído $N_1<N_2$, divida a potência de transmissão como $X=X_1+X_2$ com potências $\alpha P$ e $(1-\alpha)P$. O receptor fraco trata $X_1$ como ruído e decodifica $X_2$, obtendo $R_2=\tfrac12\log_2(1+(1-\alpha)P/(N_2+\alpha P))$. O receptor forte primeiro decodifica $X_2$ através de seu canal mais limpo, subtrai-o e então decodifica $X_1$ à taxa $R_1=\tfrac12\log_2(1+\alpha P/N_1)$. Tomar a união desses pares de taxas sobre $\alpha\in[0,1]$ produz a fronteira de capacidade.

## Exemplo resolvido

Considere um canal de transmissão gaussiano degradado com variâncias de ruído $N_1=1$, $N_2=4$ e potência total $P=4$, usando uma divisão de potência $\alpha=1/2$. A taxa privada do receptor forte é
$$R_1=\tfrac12\log_2\left(1+\frac{2}{1}\right)=\tfrac12\log_2 3=0,792481\text{ bits por uso}.$$
A taxa comum do receptor fraco é
$$R_2=\tfrac12\log_2\left(1+\frac{2}{4+2}\right)=\tfrac12\log_2\frac43=0,207519\text{ bits por uso}.$$
A soma delas é exatamente 1,000000 bit por uso, enquanto a capacidade do receptor forte de decodificar o fluxo comum é $\tfrac12\log_2(1+2/3)=0,368483$ bits, confortavelmente acima de $R_2$. Com $\alpha=1$, o usuário forte sozinho atingiria $\tfrac12\log_2 5=1,160964$ bits e o usuário fraco zero, de modo que a divisão de potência troca parte da taxa do usuário forte pelo atendimento do usuário fraco.

## Contraexemplo

O compartilhamento de tempo entre os extremos de usuário único não é ótimo em taxas intermediárias. Em $\alpha=1$, o par é $(1,160964;0)$ e em $\alpha=0$ é $(0;0,5)$. Um compartilhamento de tempo meio a meio dá $(0,580482;0,25)$. A codificação por superposição em $\alpha=0,5$ dá $(0,792481;0,207519)$, que tem taxa do usuário forte substancialmente maior e taxa do usuário fraco apenas ligeiramente menor. O ponto $(0,792481;0,207519)$ está acima da reta que une os extremos de usuário único, de modo que restringir-se ao compartilhamento de tempo ortogonal perderia pares de taxas atingíveis.

### Erro comum

Um erro comum é tratar o canal de transmissão como dois enlaces ponto a ponto independentes e somar duas capacidades de usuário único sem um termo de interferência degradada. Outro erro é inverter a ordem de superposição, atribuindo o fluxo privado ao usuário fraco e esperando que o receptor fraco o cancele; apenas o receptor mais forte tem qualidade de sinal para decodificar primeiro o fluxo comum e subtraí-lo antes de decodificar seu próprio fluxo privado.

## Conceitos relacionados

Esta aula baseia-se na capacidade de acesso múltiplo, canais gaussianos e codificação por superposição e conecta-se à codificação de rede na camada física e ao projeto de enlace descendente celular.
