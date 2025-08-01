# Todo List

Para iniciar o aplicativo vá na pasta e abra o terminal digitando o seguinte comando:

    ./main

## Commands
    list
Ele retornará uma lista completa de todas as tarefas registradas no arquivo .json.

    list <status> //O status só pode ser [todo, in-progress, done]
Ao definir um parâmetro ele irá retornar uma lista de tarefas q possua o status definido no parâmetro.

    add <description>
Adiciona uma tarefa ao arquivo .json.

    mark <id> <status>
Atualiza o status da tarefa pelo id.

    update <id> <desc>
Atualiza a descricao da tarefa pelo id.

    delete <id>
Exclui a tarefa pelo id. 