# Integrais Reais por Resíduos

## Contorno e resíduos

Os resíduos calculam muitas integrais definidas de funções reais fechando o caminho de integração com um contorno complexo. A integral real torna-se uma parte de um contorno fechado, e o teorema dos resíduos substitui a integral de contorno por uma soma sobre as singularidades envolvidas. As partes restantes devem tender a zero ou ser calculáveis.

O caso racional padrão integra uma função de x sobre toda a reta real. Feche o contorno com uma semicircunferência grande no semiplano superior. Se o grau do denominador excede o grau do numerador em pelo menos dois, a contribuição da semicircunferência se anula à medida que o raio cresce, de modo que a integral real é igual a dois pi i vezes a soma dos resíduos no semiplano superior.

Integrais trigonométricas sobre um período completo usam o círculo trigonométrico em vez disso. Substitua z no círculo trigonométrico, escreva cosseno e seno em termos de z e converta a integral real em uma integral de contorno ao redor do círculo. Os resíduos dentro do disco unitário determinam então a resposta, e a orientação é no sentido anti-horário.

## Integrandos racionais

Para um integrando com coeficientes reais, os polos ocorrem em pares conjugados. Apenas os polos do semiplano superior contribuem quando o contorno é fechado por cima, e os polos do semiplano inferior contribuiriam se o contorno fosse fechado por baixo com a orientação oposta. Escolher o semiplano de forma consistente evita erros de sinal.

Um polo sobre o eixo real não é envolvido por nenhuma das semicircunferências no limite usual. Tal integral é interpretada como um valor principal, e o contorno é indentado ao redor do polo. A indentação contribui com meio resíduo, um detalhe fácil de passar despercebido. Problemas que evitam polos reais são mais seguros em uma primeira abordagem.

Antes de calcular resíduos, verifique que o denominador não tem zeros reais e que a condição de decaimento é satisfeita. Se o numerador e o denominador têm o mesmo grau, a semicircunferência grande não se anula, e a integral pode divergir ou exigir um método diferente. A decomposição em frações parciais pode, às vezes, reduzir o problema a partes mais simples.

## Escolha do contorno

O contorno deve envolver as singularidades que você quer e evitar as singularidades que você não quer. Uma semicircunferência é natural para a reta real, um círculo para um integrando periódico e um retângulo para integrais envolvendo exponenciais ou funções hiperbólicas. A escolha é guiada pelo decaimento do integrando em diferentes direções.

Fatores exponenciais exigem o lema de Jordan. Se o integrando contém e elevado a i a z com a positivo, o semiplano superior é o lado correto porque a exponencial decai ali. Para uma frequência negativa, feche por baixo. O lema controla a semicircunferência mesmo quando o fator racional decai apenas como um sobre o módulo.

Depois de fechar o contorno, escreva a integral real como a integral de contorno menos as outras partes. Estime cada parte restante e mostre que ela tende a zero. A soma dos resíduos fornece então a resposta. Verificar a estimativa não é opcional, porque um contorno que não se anula leva a um valor errado mesmo que os resíduos sejam calculados corretamente.
